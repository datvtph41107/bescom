import React,{useEffect,useRef,useState} from 'react';
import { Link,Outlet } from 'react-router-dom';
import { shallowEqual } from 'react-redux';
import { pagePath } from '~/routes/location.ts';
import { routePrivate } from '~/config/routes.config.ts';
import { useLocale,renderMessage } from '~/core/i18n/index.js';
import { TeamAvatar } from '~/components/team/TeamAvatar';
import { Button } from '~/components/ui/Button';
import { Input } from '~/components/ui/Input';
import PageFrame from '~/layouts/PageFrame';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectSelectedSession,selectExpired,selectRestoreRevision,selectUser } from '~/redux/slices/session.slice.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { sessionKey } from '~/core/session/sessionStorage.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useSessionActions } from '~/app/context.js';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import styles from './SettingsLayout.module.css';

const paths={
  home:<><path d="m3 10 9-7 9 7v10H3z"/><path d="M9 20v-7h6v7"/></>,
  profile:<><rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="8" cy="11" r="2"/><path d="M5 16c0-3 6-3 6 0m3-6h4m-4 4h4"/></>,
  account:<><circle cx="12" cy="12" r="9"/><circle cx="12" cy="9" r="3"/><path d="M6 19c0-5 12-5 12 0"/></>,
  clock:<><circle cx="12" cy="12" r="9"/><path d="M12 7v5l4 2"/></>,
  teams:<><rect x="6" y="6" width="12" height="12" rx="2" transform="rotate(45 12 12)"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2"/></>,
  settings:<><circle cx="12" cy="12" r="3"/><path d="m12 2 2 3 4-1 2 4-2 3 2 3-2 4-4-1-2 3-2-3-4 1-2-4 2-3-2-3 2-4 4 1z"/></>,
  shield:<><path d="M12 3 4 6v6c0 5 4 8 8 10 4-2 8-5 8-10V6z"/><path d="m9 12 2 2 4-4"/></>,
  bell:<><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9"/><path d="M10 21h4"/></>,
  key:<><circle cx="8" cy="8" r="5"/><path d="m12 12 9 9m-5-5 3-3m0 6 3-3"/></>,
  down:<path d="m6 9 6 6 6-6"/>,
  grid:<><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></>,
  check:<path d="m5 12 4 4 10-10"/>,
  right:<path d="m9 6 6 6-6 6"/>,
};
function Icon({name}){return <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{paths[name]}</svg>}

const R=routePrivate;
const target=(page,teamId=null,workspaceId=null)=>({page,teamId,workspaceId});
const match=(a,b)=>a.page===b.page&&a.teamId===b.teamId&&(a.workspaceId??null)===(b.workspaceId??null);

function SettingsLink({item,active,disabled}){
  const {label,icon,destination}=item;
  return <Link to={pagePath(destination.page,destination.teamId,destination.workspaceId)} className={styles['workspace-nav']}
    aria-current={active?'page':undefined} aria-disabled={disabled||undefined} tabIndex={disabled?-1:undefined}
    onClick={e=>{if(disabled)e.preventDefault()}} onAuxClick={e=>{if(disabled)e.preventDefault()}}>
    <Icon name={icon}/><span>{label}</span>
  </Link>;
}
function Identity({item,avatar}){
  return item.kind==='account'?<span className={styles['workspace-avatar']}>{avatar}</span>
    : item.kind==='team'?<TeamAvatar name={item.name} color={item.logoColor} size="xs"/>
    : <span className={styles['scope-icon']}><Icon name="grid"/></span>;
}
function SettingsHeader({context,scopeItems,accountItems,sections,route,read,scope,busy,copy,common,roles,user,name,avatar}){
  const {navigate}=route;
  const {logout,startAccountSwitch}=useSessionActions();
  const [search,setSearch]=useState('');
  const scopeMenu=useRef(null),accountMenu=useRef(null),searchBox=useRef(null),searchInput=useRef(null);
  useEffect(()=>{
    setSearch('');
    for(const menu of [scopeMenu,accountMenu])if(menu.current)menu.current.open=false;
  },[route.page,route.teamId,route.workspaceId,scope.key]);
  useEffect(()=>{
    const outside=e=>{
      for(const menu of [scopeMenu,accountMenu])if(menu.current?.open&&!menu.current.contains(e.target))menu.current.open=false;
      if(!searchBox.current?.contains(e.target))setSearch('');
    };
    document.addEventListener('pointerdown',outside);
    return()=>document.removeEventListener('pointerdown',outside);
  },[]);
  function close(menu){if(menu.current){menu.current.open=false;menu.current.querySelector('summary')?.focus()}}
  function escape(menu,e){if(e.key==='Escape'&&menu.current?.open){e.preventDefault();close(menu)}}
  function go(destination,needsCatalog=false){
    if(busy||!scope.current()||(needsCatalog&&!read.isReady()))return;
    close(scopeMenu);close(accountMenu);setSearch('');
    navigate(destination.page,{teamId:destination.teamId,workspaceId:destination.workspaceId});
  }
  function choice(item,indent=false){
    const selected=item.kind===context.kind&&item.id===context.id;
    return <button type="button" key={item.kind+':'+item.id} className={styles['scope-choice']} data-indent={indent||undefined}
      aria-current={selected?'true':undefined} disabled={busy||(item.kind!=='account'&&!read.isReady())} onClick={()=>go(item.destination,item.kind!=='account')}>
      <Identity item={item} avatar={avatar}/><span className={styles['scope-description']}><strong>{item.name}</strong><small>{item.subtitle}{item.role?' · '+(roles[item.role]||item.role):''}</small></span>
      {selected&&<Icon name="check"/>}
    </button>;
  }
  const matches=sections.filter(item=>item.label.toLowerCase().includes(search.trim().toLowerCase()));
  return <header className={styles['workspace-header']}>
    <div className={styles['workspace-header-left']}>
      <Button variant="ghost" type="button" className={styles['workspace-home']} aria-label={common.home||'Home'} title={common.home||'Home'} disabled={busy} onClick={()=>go(target(R.home.id))}><Icon name="home"/></Button>
      <details ref={scopeMenu} className={styles['scope-menu']} onKeyDown={e=>escape(scopeMenu,e)} onToggle={e=>{if(e.currentTarget.open&&!busy)read.refresh()}}>
        <summary aria-label={copy.switch_context} aria-disabled={busy||undefined} onClick={e=>{if(busy)e.preventDefault()}}>
          <Identity item={context} avatar={avatar}/><span className={styles['scope-current']}>{context.name}</span><Icon name="down"/>
        </summary>
        <div className={styles['scope-popover']}>
          <div className={styles['scope-heading']}>{copy.account}</div>{choice(accountItems[0])}
          <div className={styles['scope-heading']}>{copy.personal_workspaces}</div>
          {read.loading?<p role="status" className={styles['scope-empty']}>{common.loading}</p>:read.failure?<div className={styles['scope-empty']} role="alert">{renderMessage(read.failure)} <Button variant="link" disabled={busy} onClick={read.refresh}>{common.retry}</Button></div>:<>
            {scopeItems.personal.length?scopeItems.personal.map(item=>choice(item)):<p className={styles['scope-empty']}>{copy.empty_workspaces}</p>}
            <div className={styles['scope-heading']}>{copy.teams}</div>
            {scopeItems.teams.length?scopeItems.teams.map(team=><div key={team.id}>{choice(team)}{team.workspaces.map(w=>choice(w,true))}</div>):<p className={styles['scope-empty']}>{copy.no_teams}</p>}
          </>}
          <div className={styles['scope-footer']}><Button variant="ghost" disabled={busy} onClick={()=>go(target(R.personalWorkspace.id))}>{copy.manage_personal}</Button>
          <Button variant="ghost" disabled={busy} onClick={()=>go(target(R.workspaces.id))}>{copy.manage_teams}</Button></div>
        </div>
      </details>
    </div>
    <div ref={searchBox} className={styles['workspace-search']} onKeyDown={e=>{if(e.key==='Escape'){e.preventDefault();setSearch('');searchInput.current?.focus()}}}>
      <Input ref={searchInput} type="search" aria-label={copy.search_settings} aria-controls={search.trim()?'settings-search-results':undefined} disabled={busy} placeholder={copy.search} value={search} onChange={e=>setSearch(e.target.value)} onKeyDown={e=>{if(e.key==='Enter'&&search.trim()&&matches[0]){e.preventDefault();go(matches[0].destination)}}}/>
      {search.trim()&&<div id="settings-search-results" className={styles['workspace-search-results']}>{matches.length?matches.map(item=><Button variant="ghost" key={item.destination.page} disabled={busy} onClick={()=>go(item.destination)}>{item.label}</Button>):<small role="status">{copy.no_matching_settings}</small>}</div>}
    </div>
    <div className={styles['workspace-header-right']}>
      <Button variant="ghost" size="icon" disabled={busy} aria-label={copy.notification_preferences} title={copy.notification_preferences} onClick={()=>go(target(R.notifications.id))}><Icon name="bell"/></Button>
      <details ref={accountMenu} className={styles['workspace-user-menu']} onKeyDown={e=>escape(accountMenu,e)}>
        <summary aria-label={copy.accountMenu} aria-disabled={busy||undefined} onClick={e=>{if(busy)e.preventDefault()}}><span className={styles['workspace-avatar']}>{avatar}</span><span className={styles['workspace-user-label']}>{user.username||name}</span><Icon name="down"/></summary>
        <div className={styles['workspace-menu-content']}>
          <div className={styles['workspace-menu-identity']}><strong>{name}</strong><span>{user.email}</span></div>
          <Button variant="ghost" disabled={busy} onClick={()=>go(target(R.account.id))}>{copy.account_settings}</Button>
          <Button variant="ghost" disabled={busy} onClick={()=>go(target(R.profile.id))}>{copy.profile}</Button>
          <Button variant="ghost" disabled={busy} onClick={()=>{close(accountMenu);if(scope.current())startAccountSwitch()}}>{copy.switch_account}</Button>
          <Button variant="ghost" disabled={busy} onClick={()=>{close(accountMenu);if(scope.current())logout()}}>{copy.sign_out}</Button>
        </div>
      </details>
    </div>
  </header>;
}

function SelectedSettings(){
  const route=useNavigation(),{page,teamId,workspaceId}=route;
  const user=useAppSelector(selectUser,shallowEqual);
  const busy=useAppSelector(selectBusy),expired=useAppSelector(selectExpired);
  const scope=useAccountScope();
  const read=useWorkspaceList(scope,!expired);
  const snapshot=useLocale(),copy=snapshot.resources.layout.SettingsLayout,common=snapshot.resources.common,roles=snapshot.resources.roles;
  const name=user.displayName||user.username||user.email,avatar=(name.trim()[0]||'B').toUpperCase();
  const account={kind:'account',id:null,name:copy.personal_account,subtitle:copy.account_settings,destination:target(R.account.id)};
  const toWorkspace=w=>({kind:w.kind==='personal'?'personal':'team-workspace',id:w.id,name:w.name,subtitle:w.kind==='personal'?copy.personal_workspace:copy.team_workspace,role:w.role,destination:w.kind==='personal'?target(R.personalWorkspaceDetail.id,null,w.id):target(R.teamWorkspaceDetail.id,w.ownerTeamID,w.id)});
  const catalog=read.data;
  const personal=(catalog?.workspaces||[]).filter(w=>w.kind==='personal').map(toWorkspace);
  const teams=(catalog?.teams||[]).map(t=>({kind:'team',id:t.id,name:t.name,subtitle:copy.team_settings,logoColor:t.logoColor,role:t.role,destination:target(R.teamProfile.id,t.id),workspaces:(catalog?.workspaces||[]).filter(w=>w.ownerTeamID===t.id).map(toWorkspace)}));
  const selectedTeam=teams.find(t=>t.id===teamId);
  const selectedWorkspace=teamId?selectedTeam?.workspaces.find(w=>w.id===workspaceId):personal.find(w=>w.id===workspaceId);
  // No remembered selection or duplicate Redux context. Route owns IDs.
  const context=workspaceId?(selectedWorkspace||{kind:teamId?'team-workspace':'personal',id:workspaceId,name:copy.workspace_settings,subtitle:teamId?copy.team_workspace:copy.personal_workspace})
    :teamId?(selectedTeam||{kind:'team',id:teamId,name:copy.team_settings,subtitle:copy.team_settings}):account;
  const item=(label,icon,destination)=>({label,icon,destination});
  const accountSections=[
    item(copy.account,'account',target(R.account.id)),item(copy.profile,'profile',target(R.profile.id)),
    item(copy.active_sessions,'clock',target(R.activeSessions.id)),item(copy.notifications,'bell',target(R.notifications.id)),
    item(copy.teams,'teams',target(R.workspaces.id)),item(copy.personal_workspaces,'grid',target(R.personalWorkspace.id)),
  ];
  const sections=workspaceId?[
    item(copy.general,'settings',teamId?target(R.teamWorkspaceDetail.id,teamId,workspaceId):target(R.personalWorkspaceDetail.id,null,workspaceId)),
    item(copy.access,'shield',teamId?target(R.teamWorkspaceAccess.id,teamId,workspaceId):target(R.personalWorkspaceAccess.id,null,workspaceId))
  ]:teamId?[
    item(copy.team_profile,'profile',target(R.teamProfile.id,teamId)),
    item(copy.members,'teams',target(R.teamMembers.id,teamId)),
    item(copy.team_access,'shield',target(R.teamAccess.id,teamId)),
    item(copy.workspaces.trim(),'grid',target(R.teamWorkspaces.id,teamId))
  ]:accountSections;
  const active=sections.find(i=>match(i.destination,route));
  const sectionTitle=active?.label||snapshot.resources.routes[page]?.title||copy.settings;
  const parent=teamId&&workspaceId?selectedTeam:null;
  return <div className={styles['workspace-shell']} inert={Boolean(expired)}>
    <SettingsHeader {...{context,scopeItems:{personal,teams},accountItems:[account],sections,route,read,scope,busy,copy,common,roles,user,name,avatar}}/>
    <div className={styles['workspace-body']}>
      <aside className={styles['workspace-sidebar']}>
        <div className={styles['workspace-sidebar-identity']}><Identity item={context} avatar={avatar}/><div><strong>{context.name}</strong><small>{context.subtitle}</small></div></div>
        <nav aria-label={context.subtitle}>
          <div className={styles['team-nav-heading']}>{workspaceId?copy.workspace_settings:teamId?copy.team_management:copy.account_settings}</div>
          {sections.map(i=><SettingsLink key={i.destination.page} item={i} active={match(i.destination,route)} disabled={busy}/>)}
          {teamId&&workspaceId&&<SettingsLink item={item(copy.team_settings,'teams',target(R.teamProfile.id,teamId))} disabled={busy}/>}
          {context.kind!=='account'&&<SettingsLink item={item(copy.account_settings,'home',target(R.account.id))} disabled={busy}/>}
        </nav>
      </aside>
      <div className={styles['settings-main']}>
        <nav className={styles['settings-breadcrumb']} aria-label={copy.settings}>
          <span>{copy.settings}</span><Icon name="right"/>
          {parent&&<><Link to={pagePath(R.teamProfile.id,teamId)} aria-disabled={busy||undefined} tabIndex={busy?-1:undefined} onClick={e=>{if(busy)e.preventDefault()}} onAuxClick={e=>{if(busy)e.preventDefault()}}>{parent.name}</Link><Icon name="right"/></>}
          <span>{context.name}</span><Icon name="right"/><strong aria-current="page">{sectionTitle}</strong>
        </nav>
        <section className={styles['workspace-content']} aria-label={sectionTitle}><PageFrame page={page} signedInWorkspace><Outlet/></PageFrame></section>
      </div>
    </div>
  </div>;
}
export default function SettingsLayout(){
  const selectionKey=useAppSelector(state=>sessionKey(selectSelectedSession(state)));
  const restoreRevision=useAppSelector(selectRestoreRevision);
  return <SelectedSettings key={JSON.stringify([selectionKey,restoreRevision])}/>;
}
