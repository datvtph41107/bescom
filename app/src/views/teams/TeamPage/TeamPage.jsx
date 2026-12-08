import React from 'react';
import { useLocale,renderMessage } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useScopedRead } from '~/hooks/useScopedRead.ts';
import { useAppDispatch } from '~/redux/hooks.ts';
import { useOperation } from '~/app/context.js';
import { workspaceApi } from '~/redux/api/workspace.api.ts';
import { teamService } from '~/services/teamService.ts';
import { staleOperation } from '~/hooks/useAction.ts';
import { isMutationOutcomeUnknown,isSessionInvalid,requestErrorCode } from '~/core/http/error.ts';
import { routePrivate } from '~/config/routes.config.ts';
import { Button } from '~/components/ui/Button';
import LoadingIndicator from '~/components/ui/LoadingIndicator';

const staleCodes=new Set(['team_not_found','team_changed','member_not_found','invitation_not_found','invitation_expired_or_changed','team_name_or_membership_changed']);

// Route owns the settings identity. Team governance never opens a working grant.
export default function TeamPage({children}){
  const {page,teamId,navigate}=useNavigation();
  const scope=useAccountScope(),sessionId=scope.record.id;
  const {busy,perform}=useOperation();
  const dispatch=useAppDispatch();
  const snapshot=useLocale(),copy=snapshot.resources.teams.TeamPage;
  const isList=page===routePrivate.workspaces.id,isCreate=page===routePrivate.createTeam.id;
  const listRead=useWorkspaceList(scope,isList);
  const detailRead=useScopedRead({
    scopeKey:!isList&&!isCreate&&teamId?scope.key:null,
    isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,
    read:({signal})=>teamService.detail(teamId,sessionId,{signal}),
  });
  const read=isList?listRead:detailRead;
  const value=detailRead.data;
  const detail=React.useMemo(()=>value?{...value,role:value.team.role}:null,[value]);
  const list=listRead.data;
  const back=()=>{if(scope.current())navigate(routePrivate.workspaces.id)};
  const invalidate=()=>dispatch(workspaceApi.util.invalidateTags([{type:'Workspaces',id:sessionId}]));
  const ready=()=>scope.current()&&(isCreate||read.isReady());
  const run=(command,{destination,actionReady}={})=>{
    const admitted=()=>ready()&&(actionReady?.()??true);
    return perform(async()=>{
      if(!admitted())return staleOperation;
      let changed=false;
      try{
        const result=await command();changed=true;
        if(scope.current()){
          if(destination)destination(result);
          else if(ready()&&!isCreate&&!isList)detailRead.refresh();
        }
        return result;
      }catch(error){
        changed=isMutationOutcomeUnknown(error)||staleCodes.has(requestErrorCode(error));
        if(changed&&ready()&&!isCreate&&!isList)detailRead.refresh();
        if(scope.current()||isSessionInvalid(error))throw error;
        return staleOperation;
      }finally{if(changed)invalidate()}
    },undefined,{isCurrent:admitted});
  };
  const model={
    page,teamId,team:detail?.team,detail,list,busy,loading:read.loading,sessionId,
    navigate,back,onInvalidSession:scope.onInvalidSession,refresh:read.refresh,
    create:body=>run(()=>teamService.create(body,sessionId),{destination:result=>navigate(routePrivate.teamProfile.id,{teamId:result.id})}),
    change:(body,actionReady)=>run(()=>teamService.change(teamId,body,sessionId),{actionReady}),
    leave:(body,actionReady)=>run(()=>teamService.change(teamId,body,sessionId),{destination:back,actionReady}),
    createWorkspace:body=>run(()=>teamService.createWorkspace(teamId,body,sessionId),{destination:result=>navigate(routePrivate.teamWorkspaceDetail.id,{teamId,workspaceId:result.id})}),
    respond:(id,action)=>run(()=>teamService.respond(id,action,sessionId),{actionReady:()=>Boolean(list?.invitations.some(i=>i.id===id))}),
    revoke:()=>run(()=>teamService.revokeSessions(teamId,sessionId)),
  };
  if(isCreate)return children(model);
  if(isList)return <>{read.failure&&<p role="alert">{renderMessage(read.failure,snapshot)}</p>}{children(model)}</>;
  if(read.loading||read.failure||!detail)return <>{read.loading?<LoadingIndicator variant="skeleton" label={copy.loading_team}/>:<p role="alert">{read.failure?renderMessage(read.failure,snapshot):copy.team_unavailable}</p>}<Button variant="secondary" disabled={busy||read.loading} onClick={read.refresh}>{copy.retry}</Button> <Button variant="link" disabled={busy} onClick={back}>{copy.your_team}</Button></>;
  return children(model);
}
