import React from 'react';
import { useResources,renderMessage } from '~/core/i18n/index.js';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectWorkspaceVisits } from '~/redux/slices/workspaceVisits.slice.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { Button } from '~/components/ui/Button';
import { Icon,NavItem,LibraryNavigation,workTarget } from '~/components/navigation/ProductNavigation.jsx';
import ContextSwitcher from './ContextSwitcher.jsx';
import NavigationSection from './NavigationSection.jsx';
import styles from './Sidebar.module.css';

export default function Sidebar({route,read,selected,team,teams,workspaces,busy,visible,onNavigate,leftSlotRef}) {
    const c=useResources(r=>r.product),common=useResources(r=>r.common);
    const visits=useAppSelector(selectWorkspaceVisits);
    const teamId=route.teamId??null;
    const isLibrary=[R.library.id,R.libraryResources.id,R.libraryKits.id,R.libraryPackages.id].includes(route.page);
    const personalWork=route.page===R.personalWork.id;
    const teamWork=route.page===R.teamWork.id;
    const working=personalWork||teamWork;
    const scoped=workspaces.filter(w=>teamId?w.kind==='team'&&w.ownerTeamID===teamId:w.kind==='personal');
    const pinned=scoped.filter(w=>visits.favorites.includes(w.id));
    const others=scoped.filter(w=>!visits.favorites.includes(w.id));
    const ownerHome=teamId?{page:R.teamHome.id,teamId}:{page:R.personalHome.id};
    const validTeam=Boolean(team&&read.isReady());
    const canCreate=!teamId||validTeam&&['owner','admin'].includes(team.role);
    const settings=working?(teamWork?{page:R.teamWorkspaceDetail.id,teamId,workspaceId:route.workspaceId}:{page:R.personalWorkspaceDetail.id,workspaceId:route.workspaceId}):teamId?{page:R.teamProfile.id,teamId}:null;
    const entry=w=><NavItem key={w.id} label={w.name} icon="layers" target={workTarget(w)} disabled={!read.isReady()}/>;
    const add=canCreate?<Button variant="ghost" size="icon" className={styles.smallAction} aria-label={c.newWorkspace} title={c.newWorkspace} disabled={busy||Boolean(teamId&&!validTeam)} onClick={()=>onNavigate(teamId?R.teamWorkspaces.id:R.personalWorkspace.id,teamId?{teamId}:{})}><Icon name="plus"/></Button>:null;
    const readState=read.loading?<p className={styles.message} role="status">{common.loading}</p>:read.failure?<p className={styles.message} role="alert">{renderMessage(read.failure)} <Button variant="link" disabled={busy} onClick={read.refresh}>{common.retry}</Button></p>:null;
    return <aside className={styles.sidebar} aria-label={isLibrary?c.library:working?c.workspaceNavigation:c.contextNavigation} hidden={!visible}>
        <div className={styles.top}>
            {isLibrary?<div className={styles.libraryIdentity}><span className={styles.workspaceMark}><Icon name="library"/></span><strong>{c.library}</strong></div>:
                <ContextSwitcher owner={team} workspace={selected} working={working} teamId={teamId} teams={teams} read={read} busy={busy} visible={visible} revision={route.revision} onChoose={id=>onNavigate(id?R.teamHome.id:R.personalHome.id,id?{teamId:id}:{})} onCreate={()=>onNavigate(R.createTeam.id)} onManage={()=>onNavigate(R.workspaces.id)}/>}
        </div>
        <nav className={styles.content} aria-label={isLibrary?c.library:working?c.workspaceNavigation:c.contextNavigation}>
            {isLibrary?<LibraryNavigation/>:working?<>
                <NavItem label={c.backToDirectory} icon="back" target={ownerHome} disabled={Boolean(teamId&&!validTeam)}/>
                {teamWork&&<NavItem label={c.overview} icon="home" target={{page:R.teamWork.id,teamId,workspaceId:route.workspaceId}} disabled={!validTeam}/>}
                {personalWork&&<div ref={leftSlotRef} className={styles.readerSlot}/>}
            </>:<>
                <NavItem label={c.overview} icon="home" target={ownerHome} disabled={Boolean(teamId&&!validTeam)}/>
                {teamId&&validTeam&&<NavItem label={c.teamMembers} icon="users" target={{page:R.teamMembers.id,teamId}}/>}
                {readState||<>
                    {!!pinned.length&&<NavigationSection key={'favorites:'+String(teamId)} label={c.favorites}>{pinned.map(entry)}</NavigationSection>}
                    <NavigationSection key={'workspaces:'+String(teamId)} label={c.workspaces} action={add}>
                        {others.map(entry)}
                        {!scoped.length&&<p className={styles.message}>{c.noWorkspaces}</p>}
                        {!!pinned.length&&!others.length&&<p className={styles.message}>{c.allFavorited}</p>}
                    </NavigationSection>
                </>}
                {!teamId&&<NavItem label={c.manageTeams} icon="users" target={{page:R.workspaces.id}}/>}
            </>}
        </nav>
        {settings&&<div className={styles.bottom}><NavItem label={working?c.workspaceSettings:c.teamSettings} icon="settings" target={settings} disabled={Boolean(teamId&&!validTeam)}/></div>}
    </aside>;
}
