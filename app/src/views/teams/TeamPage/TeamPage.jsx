import LoadingIndicator from '~/components/ui/LoadingIndicator';
import { routePrivate } from '~/config/routes.config.ts';
import { useLocale, message, requestErrorMessage, renderMessage } from '~/core/i18n/index.js';
import React,{useEffect,useState,useRef} from 'react';
import { useAppDispatch, useAppSelector } from '~/redux/hooks.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useSessionActions, useOperation } from '~/app/context.js';
import { selectCurrentTeam, setCurrentTeam as updateCurrentTeam, setRouteTeam as updateRouteTeam } from '~/redux/slices/workspace.slice.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { workspaceApi } from '~/redux/api/workspace.api.ts';
import { readTeamSelection, writeTeamSelection } from '~/core/session/teamSelection.ts';
import { staleOperation } from '~/hooks/useAction.ts';
import { Button } from '~/components/ui/Button/index.js';
import { Breadcrumb } from '~/components/ui/Breadcrumb/index.js';
import { workspaceService } from '~/services/workspaceService.ts';
import { teamService } from '~/services/teamService.ts';
import { isSessionInvalid, isMutationOutcomeUnknown, requestErrorCode } from '~/core/http/error.ts';


// A short-lived receipt is only for rendering the selected team label.
// The server still checks grants on every detail read and mutation.
const teamLabelFreshFor = 15_000;
function verifiedTeamLabel(detail) {
  return detail.teamAccessExpiresAt ? {...detail.team, checkedAt: Date.now(), accessExpiresAt: detail.teamAccessExpiresAt} : null;
}
function canReuseTeamLabel(label, id) {
  const now = Date.now();
  return label?.id === id && Number.isFinite(label.checkedAt) &&
    now >= label.checkedAt && now - label.checkedAt < teamLabelFreshFor &&
    Date.parse(label.accessExpiresAt) > now;
}

// The list projects the actor's workspace metadata, own role and incoming
// invitations, not other members, outgoing invitations or team grants.
const listChangingActions = new Set(['update_team_profile','transfer','leave','leave_and_delete','change_role','remove_member']);
const staleMembershipErrors = new Set(['workspace_not_found','workspace_forbidden','team_not_found','team_changed','team_name_or_membership_changed','transfer_ownership_first']);
const staleDetailErrors = new Set(['member_not_found','already_team_member','invitation_not_found','team_access_required','team_access_expired']);

// Team governance is independent of a workspace grant. An explicit open
// may issue a grant for the first workspace; IDs are never interchangeable.
async function readTeam(id,sessionId,{signal,current,allowGrant=false,requireGrant=false}){
  if(!current())throw new Error('aborted');
  const detail=await teamService.detail(id,sessionId,{signal});
  if(!current())throw new Error('aborted');
  const workspaceID=detail.workspaces[0]?.id;
  let teamAccessExpiresAt;
  if(workspaceID){
    try{
      let workspace;
      try{workspace=await workspaceService.workspace(workspaceID,sessionId,{signal})}
      catch(error){
        if(!allowGrant||requestErrorCode(error)!=='team_access_required'||!current())throw error;
        await workspaceService.enterWorkspace(workspaceID,sessionId);
        if(!current())throw new Error('aborted');
        workspace=await workspaceService.workspace(workspaceID,sessionId,{signal});
      }
      if(workspace.workspace.ownerTeamID!==id)throw new Error('unexpected_response');
      teamAccessExpiresAt=workspace.teamAccessExpiresAt;
    }catch(error){
      if(requireGrant||!current()||!['team_access_required','team_access_expired'].includes(requestErrorCode(error)))throw error;
    }
  }else if(requireGrant){throw new Error('workspace_not_found')}
  return {...detail,role:detail.team.role,workspaceID,teamAccessExpiresAt};
}
function openTeam(id,sessionId,options){return readTeam(id,sessionId,{...options,allowGrant:true,requireGrant:true})}

// The route view provides its ready content; this boundary owns team reads,
// access-grant acquisition and route-scoped commands.
export default function TeamPage({children}){
  const {page,teamId,navigate}=useNavigation();
  const scope=useAccountScope();
  const selection=scope.record,sessionId=selection.id;
  const {startAccountSwitch}=useSessionActions();
  const {busy,perform}=useOperation();
  const dispatch=useAppDispatch();
  const currentTeam=useAppSelector(selectCurrentTeam);
  const current=scope.current,onInvalidSession=scope.onInvalidSession;
  function setCurrentTeam(team){
    if(current()){
      dispatch(updateCurrentTeam(team));
      if(current())writeTeamSelection(sessionId,team?.id);
    }
  }
  function setRouteTeam(team){if(current())dispatch(updateRouteTeam(team))}
  function signInAgain(){if(!current()||busy)return;startAccountSwitch(selection.user.email)}

  const snapshot=useLocale();
  const copy=snapshot.resources.teams.TeamPage;
  const [result,setResult]=useState(null);
  const [{revision,allowGrant},setAttempt]=useState({revision:0,allowGrant:true});
  const revisionRef=useRef(0);
  const [exitTeamId,setExitTeamId]=useState(null);
  const back=()=>{if(current())navigate(routePrivate.workspaces.id)};
  const invalidateList=()=>dispatch(workspaceApi.util.invalidateTags([{type:'Workspaces',id:sessionId}]));
  function refresh({readList=true,grant=false}={}){
    if(!current()||revisionRef.current!==revision)return;
    const next=++revisionRef.current;
    setAttempt({revision:next,allowGrant:grant});
    if(needsList&&readList)listRead.refresh();
  }
  const needsList=page===routePrivate.workspaces.id||page===routePrivate.leaveTeam.id;
  const listRead=useWorkspaceList(scope,needsList);
  // The list belongs to RTK Query. Only the dependent detail/grant attempt
  // remains local, keyed to the list's exact successful request when required.
  const listRequestId=needsList?listRead.requestId:undefined;
  const snapshotResult=result?.revision===revision&&result.listRequestId===listRequestId&&
    (!needsList||listRead.data)?result:null;
  const detail=snapshotResult?.detail??null;
  const failure=listRead.failure??snapshotResult?.failure??null;
  // The server-confirmed membership list does not depend on the optional
  // remembered team label. Reveal it as soon as this query succeeds; leave
  // detail still requires its own attempt, and commands remain gated below.
  const list=page===routePrivate.workspaces.id&&!failure
    ? listRead.data : snapshotResult&&needsList&&!failure?listRead.data:null;
  const loading=page!==routePrivate.createTeam.id&&!failure&&!snapshotResult;
  useEffect(()=>{
    const controller=new AbortController(),signal=controller.signal;
    const routeCurrent=()=>current()&&!signal.aborted&&revisionRef.current===revision;
    const readCurrent=()=>routeCurrent()&&(!needsList||listRead.isReady());
    if(!routeCurrent())return()=>controller.abort();
    setRouteTeam(null);
    if(page===routePrivate.createTeam.id||!readCurrent())return()=>controller.abort();

    async function load(){
      let detail=null,failure=null;
      try{
        if(needsList){
          const list=listRead.data;
          if(!list||!readCurrent())return;
          const teams=list.teams;
          if(page===routePrivate.workspaces.id){
            const remembered=teams.find(item=>item.id===readTeamSelection(sessionId));
            if(!remembered)setCurrentTeam(null);
            else if(revision===0&&canReuseTeamLabel(currentTeam,remembered.id)){
              // The list supplies current display metadata. Preserve the original
              // check time; re-rendering or revisiting cannot extend the receipt.
              setCurrentTeam({...remembered,checkedAt:currentTeam.checkedAt,accessExpiresAt:currentTeam.accessExpiresAt});
            }else{
              // First restoration, stale receipt or explicit refresh: read only,
              // never issue a grant just to display a selected-team label.
              try{
                const value=await readTeam(remembered.id,sessionId,{signal,current:readCurrent});
                if(readCurrent()){
                  setCurrentTeam(verifiedTeamLabel(value));
                }
              }catch(error){
                if(!readCurrent())return;
                if(isSessionInvalid(error))throw error;
                setCurrentTeam(null);
              }
            }
            return;
          }
          // Non-owners can leave even without an active team grant.
          const team=teams.find(item=>item.id===teamId);
          if(!team)throw new Error('workspace_not_found');
          setRouteTeam(team);
          if(team.role!=='owner')return;
        }
        if(!teamId)throw new Error('workspace_not_found');
        // A refresh after a write must not automatically recreate a grant.
        const value=await readTeam(teamId,sessionId,{signal,current:readCurrent,allowGrant:allowGrant&&page!==routePrivate.leaveTeam.id});
        if(!readCurrent())return;
        detail=value;
        const team=value.team;
        setRouteTeam(team);
        if(page!==routePrivate.leaveTeam.id)setCurrentTeam(verifiedTeamLabel(value));
      }catch(error){
        if(!readCurrent())return;
        failure=error?.message?requestErrorMessage(error):message('teams.TeamPage.loadFailed');
        if(teamId&&currentTeam?.id===teamId&&['team_access_required','team_access_expired','workspace_not_found','team_not_found'].includes(requestErrorCode(error)))setCurrentTeam(null);
        if(isSessionInvalid(error)) {
          // Reconcile the exact captured session; a failed reconciliation
          // must not become an unhandled rejection or replace the read error.
          try { await onInvalidSession(); }
          catch { if(readCurrent()) console.warn('Bescom: team session reconciliation failed.'); }
        }
      }finally{
        if(readCurrent())setResult({revision,listRequestId,detail,failure});
      }
    }
    void load();
    return()=>controller.abort();
  },[page,teamId,sessionId,scope.key,revision,allowGrant,needsList,listRequestId,listRead.data]);

  // Only the ready attempt that rendered the command may admit it.
  // Refresh invalidates the attempt synchronously, before React renders.
  const isReady=()=>current()&&revisionRef.current===revision&&
    (page===routePrivate.createTeam.id||Boolean(snapshotResult&&!failure&&(!needsList||listRead.isReady())));
  const run=(operation, actionReady)=> {
    const admitted=()=>isReady()&&(actionReady?.()??true);
    return perform(async()=>{
      if(!admitted())return staleOperation;
      try{return await operation()}
      catch(error){
        // A deliberate read refresh invalidates readiness, not the error
        // feedback for the originating route.
        if(current()||isSessionInvalid(error))throw error;
        return staleOperation;
      }
    },undefined,{isCurrent:admitted});
  };

  function switchTeam(id){
    return run(async()=>{
      if(!list?.teams.some(item=>item.id===id))return staleOperation;
      setExitTeamId(null);
      try{
        const result=await openTeam(id,sessionId,{current:isReady});
        if(isReady())setCurrentTeam(verifiedTeamLabel(result));
      }catch(error){
        if(isReady()&&['team_access_expired','team_access_required'].includes(requestErrorCode(error))){
          const candidate=list?.teams.find(item=>item.id===id&&item.role!=='owner');
          setExitTeamId(candidate?.id??null);
          if(currentTeam?.id===id)setCurrentTeam(null);
        }
        throw error;
      }
    });
  }
  function create(body){
    return run(async()=>{
      let listChanged=false;
      try{
        const result=await teamService.create(body,sessionId);
        listChanged=true;
        if(!current())return;
        // Creation is committed even if team access cannot be issued.
        try{
          const value=await openTeam(result.id,sessionId,{current});
          if(current())setCurrentTeam(verifiedTeamLabel(value));
        }finally{back()}
      }catch(error){
        listChanged ||= isMutationOutcomeUnknown(error);
        throw error;
      }finally{if(listChanged)invalidateList()}
    });
  }
  function change(body,actionReady){
    return run(async()=>{
      const affectsList=listChangingActions.has(body.action);
      let listChanged=false;
      try{
        await teamService.change(teamId,body,sessionId);
        listChanged=affectsList;
        if(isReady())refresh({readList:false});
      }catch(error){
        const code=requestErrorCode(error);
        const unknown=isMutationOutcomeUnknown(error);
        listChanged=(affectsList&&unknown)||staleMembershipErrors.has(code);
        if(isReady()&&(unknown||listChanged||staleDetailErrors.has(code)))refresh({readList:false});
        throw error;
      }finally{
        if(listChanged)invalidateList();
      }
    },actionReady);
  }
  function leave(body,actionReady){
    return run(async()=>{
      let listChanged=false;
      try{
        await teamService.change(teamId,body,sessionId);
        listChanged=true;
        if(!current())return;
        if(currentTeam?.id===teamId||readTeamSelection(sessionId)===teamId)setCurrentTeam(null);
        back();
      }catch(error){
        const code=requestErrorCode(error);
        listChanged=isMutationOutcomeUnknown(error)||staleMembershipErrors.has(code);
        if(isReady()&&(listChanged||staleDetailErrors.has(code)))refresh({readList:false});
        throw error;
      }finally{
        if(listChanged)invalidateList();
      }
    },actionReady);
  }
  const team=detail?.team??list?.teams.find(item=>item.id===teamId);
  const exitTeam=list?.teams.find(item=>item.id===exitTeamId&&item.role!=='owner');
  const model = {
    page, teamId, team, detail, list,
    currentTeam: page===routePrivate.workspaces.id&&loading ? null : currentTeam,
    busy, loading, sessionId, revision,
    navigate, create, switchTeam, change, leave, back, refresh: () => refresh(), onInvalidSession, signInAgain,
    respond: (id,action) => run(async()=>{
      if(!list?.invitations.some(item=>item.id===id))return staleOperation;
      let listChanged=false;
      try{
        await teamService.respond(id,action,sessionId);
        listChanged=true;
      }catch(error){
        listChanged=isMutationOutcomeUnknown(error)||['invitation_expired_or_changed','invitation_not_found','team_not_found'].includes(requestErrorCode(error));
        throw error;
      }finally{if(listChanged)invalidateList()}
    }),
    revoke: () => run(async()=>{
      try{
        await teamService.revokeSessions(teamId,sessionId);
        if(current()){
          if(currentTeam?.id===teamId||readTeamSelection(sessionId)===teamId)setCurrentTeam(null);
          back();
        }
      }catch(error){
        const code=requestErrorCode(error);
        if(isReady()&&(isMutationOutcomeUnknown(error)||staleMembershipErrors.has(code)||staleDetailErrors.has(code)))refresh({readList:false});
        if(staleMembershipErrors.has(code))invalidateList();
        throw error;
      }
    }),
  };
  // This boundary owns data readiness and operation scope, not page selection.
  if(page===routePrivate.createTeam.id)return children(model);
  if(page===routePrivate.workspaces.id)return <>{exitTeam&&<p className="notice">{copy.you_can_leave}{exitTeam.name}{copy.without_an_active_team_grant}<Button variant="link" disabled={busy} onClick={()=>navigate(routePrivate.leaveTeam.id, { teamId: exitTeam.id })}>{copy.leave_team}</Button></p>}{failure&&<p role="alert" className="error">{renderMessage(failure,snapshot)}</p>}{children(model)}</>;
  if(loading||failure||!team||(page!==routePrivate.leaveTeam.id&&!detail))return <><Breadcrumb busy={busy} items={[{label:copy.your_team,onClick:back},{label:page===routePrivate.leaveTeam.id?copy.leave_team:copy.team_settings}]}/>{loading?<LoadingIndicator variant="skeleton" label={copy.loading_team}/>:<p role={failure?'alert':'status'}>{failure?renderMessage(failure,snapshot):copy.team_unavailable}</p>}<Button variant="secondary" disabled={busy||loading} onClick={()=>refresh()}>{copy.retry}</Button> <Button variant="link" disabled={busy} onClick={signInAgain}>{copy.sign_in_again}</Button></>;
  return children(model);
}
