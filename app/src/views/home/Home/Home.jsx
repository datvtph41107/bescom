import React from 'react';
import { useResources, useLocale, useDateFormatter } from '~/core/i18n/index.js';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectUser } from '~/redux/slices/session.slice.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { selectWorkspaceVisits } from '~/redux/slices/workspaceVisits.slice.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { Button } from '~/components/ui/Button';
import { TeamAvatar } from '~/components/team/TeamAvatar';
import { Icon, workTarget } from '~/components/navigation/ProductNavigation.jsx';
import { ReadState } from '~/views/workspaces/WorkspaceCatalog.jsx';
import s from '~/views/workspaces/ProductViews.module.css';
import styles from './Home.module.css';

export default function Home(){
    const c=useResources(r=>r.product),roles=useResources(r=>r.roles),user=useAppSelector(selectUser),busy=useAppSelector(selectBusy),visits=useAppSelector(selectWorkspaceVisits);
    const {locale}=useLocale(),date=useDateFormatter(locale),route=useNavigation(),scope=useAccountScope(),read=useWorkspaceList(scope);
    const catalog=read.data,workspaces=catalog?.workspaces||[],teams=catalog?.teams||[];
    const recent=visits.recent.flatMap(v=>{const w=workspaces.find(w=>w.id===v.id);return w?[{workspace:w,openedAt:v.openedAt}]:[]});
    const favorites=workspaces.filter(w=>visits.favorites.includes(w.id));
    const last=recent[0]?.workspace;
    const go=(r,options={})=>{if(!busy&&scope.current())route.navigate(r.id,options)};
    const open=w=>{if(read.isReady()&&!busy){const t=workTarget(w);route.navigate(t.page,t)}};
    const name=user?.displayName||user?.username||'Bescom';
    const owner=w=>w.kind==='personal'?c.personal:teams.find(t=>t.id===w.ownerTeamID)?.name||c.teams;
    const create=()=>go(R.personalWorkspace);
    function workspaceRow(w,openedAt){return <button key={w.id} className={styles.row} disabled={busy||!read.isReady()} onClick={()=>open(w)}><span className={styles.rowIcon}><Icon name="layers"/></span><span className={styles.rowText}><strong>{w.name}</strong><small>{owner(w)}</small></span>{openedAt&&<time className={styles.date} dateTime={new Date(openedAt).toISOString()}>{date(new Date(openedAt).toISOString(),'date')}</time>}<Icon name="chevron"/></button>}
    return <div className={s.page+' '+styles.home}>
      <header className={s.heading}><div><h1>{c.welcome}, {name}.</h1><p>{c.tagline}</p></div><Button disabled={busy} onClick={create}><Icon name="plus"/>{c.newWorkspace}</Button></header>
      <div className={styles.columns}>
        <div className={styles.primary}>
          <section className={styles.hero}>
            <div className={styles.heroCopy}><span className={styles.eyebrow}>{last?c.continueWorking:c.brandStory}</span><h2>{last?last.name:c.workEmpty}</h2><p>{last?c.continueDescription:c.nextDescription}</p><Button variant="outline" disabled={busy||(last&&!read.isReady())} onClick={()=>last?open(last):create()}><Icon name="arrow"/>{last?c.open:c.createPersonal}</Button></div>
            <div className={styles.art} aria-hidden="true"><div className={styles.artBack}/><div className={styles.artPaper}><small>{c.wordOfMoment}</small><span>Curiosity<b>.</b></span><p>{c.curiosityDefinition}</p></div><div className={styles.artNote}>A little progress<br/>every day.</div></div>
          </section>
          <div className={styles.quick}><Button variant="link" disabled={busy} onClick={create}><Icon name="plus"/>{c.createPersonal}</Button><Button variant="link" disabled={busy} onClick={()=>go(R.library)}><Icon name="library"/>{c.browseLibrary}</Button><Button variant="link" disabled={busy} onClick={()=>go(R.workspaces)}><Icon name="users"/>{c.teams}</Button></div>
          <ReadState read={read}>
            <section className={styles.section}><div className={styles.sectionHead}><h2>{c.recent}</h2><Button variant="link" disabled={busy} onClick={()=>go(R.workspaceDirectory)}>{c.all}<Icon name="arrow"/></Button></div><div className={styles.tableHeader}><span>{c.name}</span><span>{c.lastOpened} · {c.thisSession}</span></div>{recent.length?recent.slice(0,6).map(v=>workspaceRow(v.workspace,v.openedAt)):<p className={styles.emptyText}>{c.recentEmpty}</p>}</section>
            {!!favorites.length&&<section className={styles.section}><div className={styles.sectionHead}><h2>{c.favorites}</h2><small>{c.thisSession}</small></div>{favorites.map(w=>workspaceRow(w))}</section>}
            {!!catalog?.invitations.length&&<section className={styles.section}><div className={styles.sectionHead}><h2>{c.invitations}</h2><Button variant="link" disabled={busy} onClick={()=>go(R.workspaces)}>{c.manage}</Button></div>{catalog.invitations.map(i=><div key={i.id} className={styles.invitation}><span className={styles.rowIcon}><Icon name="users"/></span><span className={styles.rowText}><strong>{i.name}</strong><small>{roles[i.role]||i.role}</small></span><Button variant="outline" disabled={busy} onClick={()=>go(R.workspaces)}>{c.open}</Button></div>)}</section>}
          </ReadState>
          <section className={styles.section}><div className={styles.sectionHead}><h2>{c.discoveryHeading}</h2><Button variant="link" disabled={busy} onClick={()=>go(R.library)}>{c.browseLibrary}<Icon name="arrow"/></Button></div><div className={styles.discover}>{[[R.libraryResources,c.resources,c.resourceDescription,'file'],[R.libraryKits,c.kits,c.kitDescription,'layers'],[R.libraryPackages,c.packages,c.packageDescription,'package']].map(([r,label,desc,icon])=><button key={r.id} className={styles.discoveryItem} onClick={()=>go(r)} disabled={busy}><span className={styles.discoveryCover} data-kind={icon}><Icon name={icon}/><span>{label}</span></span><strong>{label}</strong><small>{desc}</small></button>)}</div></section>
        </div>
        <aside className={styles.rail} aria-label={c.yourSpaces}>
          <section><h2>{c.yourSpaces}</h2><ReadState read={read}><button className={styles.railRow} onClick={()=>go(R.personalHome)} disabled={busy}><span className={styles.rowIcon}><Icon name="user"/></span><span className={styles.rowText}><strong>{c.personal}</strong><small>{workspaces.filter(w=>w.kind==='personal').length} · {c.workspaceCount}</small></span><Icon name="chevron"/></button>{teams.map(t=><button key={t.id} className={styles.railRow} disabled={busy||!read.isReady()} onClick={()=>go(R.teamHome,{teamId:t.id})}><TeamAvatar name={t.name} color={t.logoColor} size="xs"/><span className={styles.rowText}><strong>{t.name}</strong><small>{workspaces.filter(w=>w.ownerTeamID===t.id).length} · {c.workspaceCount}</small></span><Icon name="chevron"/></button>)}</ReadState></section>
          <section><h2>{c.getStarted}</h2>{[[c.createPersonal,c.spaceDescription,'plus',R.personalWorkspace],[c.libraryStep,c.libraryStepDescription,'library',R.library],[c.teamStep,c.teamStepDescription,'users',R.createTeam]].map(([label,desc,icon,r])=><button key={r.id} className={styles.step} disabled={busy} onClick={()=>go(r)}><span className={styles.rowIcon}><Icon name={icon}/></span><span className={styles.rowText}><strong>{label}</strong><small>{desc}</small></span></button>)}</section>
          <section><span className={styles.eyebrow}>{c.reminder}</span><blockquote>A little progress<br/>every day.</blockquote><p>{c.reminderText}</p></section>
        </aside>
      </div>
    </div>;
}
