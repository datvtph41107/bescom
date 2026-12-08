import React from 'react';
import { useResources } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { Button } from '~/components/ui/Button';
import { WorkspaceCatalog,ReadState } from '../WorkspaceCatalog.jsx';
import s from '../ProductViews.module.css';
export default function Directory(){const c=useResources(r=>r.product),route=useNavigation(),scope=useAccountScope(),read=useWorkspaceList(scope),busy=useAppSelector(selectBusy);const personal=route.page===R.personalHome.id,teamPage=route.page===R.teamHome.id,team=read.data?.teams.find(t=>t.id===route.teamId);const items=(read.data?.workspaces||[]).filter(w=>personal?w.kind==='personal':teamPage?w.ownerTeamID===route.teamId:true);const create=<Button disabled={busy} onClick={()=>route.navigate(teamPage?R.teamWorkspaces.id:R.personalWorkspace.id,{teamId:teamPage?route.teamId:null})}>{teamPage?c.manage:c.createPersonal}</Button>;
return <div className={s.page}><div className={s.heading}><div><h1>{personal?c.personal:teamPage?team?.name||c.teams:c.all}</h1><p>{teamPage?team?.tagline||'':c.nextDescription}</p></div>{!teamPage&&create}{team&&<Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.teamProfile.id,{teamId:team.id})}>{c.teamSettings}</Button>}</div>
<ReadState read={read}>{teamPage&&!team?<div className={s.empty}><h2>{c.noAccess}</h2><p>{c.noAccessDescription}</p><Button onClick={()=>route.navigate(R.workspaceDirectory.id)}>{c.all}</Button></div>:<>{team&&<div className={s.actions}><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.teamMembers.id,{teamId:team.id})}>{c.teamMembers}</Button>{create}</div>}<section className={s.section}><h2>{c.workspaces}</h2><WorkspaceCatalog items={items} teams={read.data?.teams||[]} read={read} emptyAction={create}/></section></>}</ReadState></div>}
