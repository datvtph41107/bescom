import React,{useEffect,useState} from 'react';
import { useAppDispatch } from '~/redux/hooks.ts';
import { recordWorkspaceVisit } from '~/redux/slices/workspaceVisits.slice.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useScopedRead } from '~/hooks/useScopedRead.ts';
import { workspaceService } from '~/services/workspaceService.ts';
import { useOperation } from '~/app/context.js';
import { useResources } from '~/core/i18n/index.js';
import { Button } from '~/components/ui/Button';
import { ReadState } from '../WorkspaceCatalog.jsx';
import s from '../ProductViews.module.css';
export default function Workbench(){const route=useNavigation(),scope=useAccountScope(),c=useResources(r=>r.product),roles=useResources(r=>r.roles),{busy,perform}=useOperation();const dispatch=useAppDispatch();const {workspaceId:id,teamId}=route;const team=Boolean(teamId);
function validate(data){const w=data.workspace;if(w.id!==id||(team?w.kind!=='team'||w.ownerTeamID!==teamId:w.kind!=='personal'||w.ownerUserID!==scope.record.user.id))throw new Error('unexpected_response');return data}
const meta=useScopedRead({scopeKey:scope.key&&id?JSON.stringify([scope.key,id]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:async({signal})=>validate(await workspaceService.settings(id,scope.record.id,{signal}))});
const grant=meta.data?.teamAccessExpiresAt;const [expiredGrant,setExpiredGrant]=useState(null);
useEffect(()=>{if(!grant)return;const remaining=Date.parse(grant)-Date.now();if(remaining<=0){setExpiredGrant(grant);return}const timer=setTimeout(()=>setExpiredGrant(grant),Math.min(remaining,2147483647));return()=>clearTimeout(timer)},[grant]);
const eligible=Boolean(meta.data&&(!team||(grant&&grant!==expiredGrant&&Date.parse(grant)>Date.now())));
const work=useScopedRead({scopeKey:eligible?JSON.stringify([scope.key,id,grant]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:async({signal})=>validate(await workspaceService.workspace(id,scope.record.id,{signal}))});
useEffect(()=>{if(work.data&&eligible&&scope.current())dispatch(recordWorkspaceVisit({id,openedAt:Date.now()}));},[work.data,eligible,id,dispatch]);
function enter(){if(busy||!meta.isReady())return;void perform(async()=>{await workspaceService.enterWorkspace(id,scope.record.id);if(scope.current())meta.refresh()},undefined,{isCurrent:meta.isReady})}
const settings=()=>route.navigate(team?R.teamWorkspaceDetail.id:R.personalWorkspaceDetail.id,{teamId,workspaceId:id});
return <div className={s.page}><ReadState read={meta}><div className={s.breadcrumb}>{team?c.teams:c.personal} / {meta.data?.workspace.name}</div><div className={s.heading}><div><h1>{meta.data?.workspace.name}</h1><p>{meta.data?.workspace.tagline}</p></div><Button variant="outline" disabled={busy} onClick={settings}>{c.workspaceSettings}</Button></div><div className={s.tabs}><Button variant="ghost" aria-current="page">{c.overview}</Button></div>
{!eligible?<div className={s.empty}><h2>{c.enter}</h2><p>{c.accessDescription}</p><Button disabled={busy||!meta.isReady()} onClick={enter}>{c.enter}</Button></div>:<ReadState read={work}><dl className={s.metadata}><div><dt>{c.scope}</dt><dd>{team?c.teams:c.personal}</dd></div><div><dt>{c.role}</dt><dd>{roles[work.data?.role]||work.data?.role}</dd></div></dl><div className={s.workContent}><div className={s.empty}><h2>{c.workEmpty}</h2><p>{c.workDescription}</p><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.library.id)}>{c.explore}</Button></div></div></ReadState>}</ReadState></div>}
