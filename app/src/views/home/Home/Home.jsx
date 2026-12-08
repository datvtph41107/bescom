import React from 'react';
import { useResources } from '~/core/i18n/index.js';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectUser } from '~/redux/slices/session.slice.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { Button } from '~/components/ui/Button';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { WorkspaceCatalog,ReadState } from '~/views/workspaces/WorkspaceCatalog.jsx';
import s from '~/views/workspaces/ProductViews.module.css';
export default function Home(){const c=useResources(r=>r.product),user=useAppSelector(selectUser),busy=useAppSelector(selectBusy),route=useNavigation(),scope=useAccountScope(),read=useWorkspaceList(scope);const go=r=>route.navigate(r.id);
const create=<Button disabled={busy} onClick={()=>go(R.personalWorkspace)}>{c.createPersonal}</Button>;
return <div className={s.page}><div className={s.heading}><div><h1>{c.welcome}, {user?.displayName||user?.username||'Bescom'}.</h1><p>{c.tagline}</p></div></div>
<section className={s.hero}><div><small className={s.muted}>DISCOVER · BUILD · CONNECT</small><h2>{c.next}</h2><p>{c.nextDescription}</p><div className={s.actions}>{create}<Button variant="outline" disabled={busy} onClick={()=>go(R.library)}>{c.explore}</Button></div></div><div className={s.editorial}><small>WORD OF THE MOMENT</small>Curiosity<b>.</b></div></section>
<section className={s.section}><h2>{c.yourSpaces}</h2><ReadState read={read}><WorkspaceCatalog items={read.data?.workspaces||[]} teams={read.data?.teams||[]} read={read} emptyAction={create}/></ReadState></section>
{!!read.data?.invitations.length&&<section className={s.section}><h2>{c.invitations}</h2><p>{c.invitationDescription}</p><Button variant="outline" onClick={()=>go(R.workspaces)} disabled={busy}>{c.manage}</Button></section>}
<section className={s.section}><h2>{c.start}</h2><div className={s.actions}><Button variant="outline" onClick={()=>go(R.createTeam)} disabled={busy}><Icon name="users"/>{c.createTeam}</Button><Button variant="outline" onClick={()=>go(R.workspaceDirectory)} disabled={busy}><Icon name="layers"/>{c.all}</Button></div></section></div>}
