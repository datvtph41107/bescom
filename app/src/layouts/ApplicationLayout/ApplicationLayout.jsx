import React,{useState,useRef,useEffect} from 'react';
import { Outlet } from 'react-router-dom';
import { PageFeedback } from '~/layouts/PageFrame';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectUser,selectExpired } from '~/redux/slices/session.slice.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useSessionActions } from '~/app/context.js';
import { useResources,renderMessage } from '~/core/i18n/index.js';
import { routePrivate as R } from '~/config/routes.config.ts';
import { TeamAvatar } from '~/components/team/TeamAvatar';
import { Button } from '~/components/ui/Button';
import { Icon,NavItem,LibraryNavigation,libraryPages,workTarget } from '~/components/navigation/ProductNavigation.jsx';
import styles from './ApplicationLayout.module.css';
export default function ApplicationLayout(){
 const route=useNavigation(),scope=useAccountScope(),busy=useAppSelector(selectBusy),expired=useAppSelector(selectExpired),user=useAppSelector(selectUser);
 const read=useWorkspaceList(scope,!expired),c=useResources(r=>r.product),common=useResources(r=>r.common),roles=useResources(r=>r.roles),title=useResources(r=>r.routes[route.page]?.title);
 const {logout,startAccountSwitch}=useSessionActions();
 const [left,setLeft]=useState(()=>!window.matchMedia('(max-width:650px)').matches),[right,setRight]=useState(false),[focus,setFocus]=useState(false),[width,setWidth]=useState(240),[rightWidth,setRightWidth]=useState(310);
 const [leftSlot,setLeftSlot]=useState(null),[rightSlot,setRightSlot]=useState(null);
 const [filter,setFilter]=useState('');const menu=useRef(null),account=useRef(null),contextMenu=useRef(null),newMenu=useRef(null);
 const catalog=read.data,workspaces=catalog?.workspaces||[],teams=catalog?.teams||[];
 const selected=workspaces.find(w=>w.id===route.workspaceId&&w.ownerTeamID===(route.teamId??null));
 const team=teams.find(t=>t.id===route.teamId);
 const name=user?.displayName||user?.username||user?.email||'Bescom';
 const isLibrary=libraryPages.includes(route.page),isReader=route.page===R.personalWork.id;
 const leftOpen=left&&!focus,rightOpen=right&&!focus;
 function go(page,options={}){if(busy||!scope.current())return;route.navigate(page,options);for(const m of [menu,account,contextMenu,newMenu])if(m.current)m.current.open=false;}
 useEffect(()=>{document.title=(title?title+' | ':'')+'Bescom'},[title]);
 useEffect(()=>{if(window.matchMedia('(max-width:650px)').matches)setLeft(false);setFilter('');for(const m of [menu,account,contextMenu,newMenu])if(m.current)m.current.open=false},[route.revision,scope.cacheKey]);
 useEffect(()=>{const close=e=>{for(const m of [menu,account,contextMenu,newMenu])if(m.current&&!m.current.contains(e.target))m.current.open=false};const esc=e=>{if(e.key==='Escape')for(const m of [menu,account,contextMenu,newMenu])if(m.current?.open){m.current.open=false;m.current.querySelector('summary')?.focus()}};document.addEventListener('pointerdown',close);document.addEventListener('keydown',esc);return()=>{document.removeEventListener('pointerdown',close);document.removeEventListener('keydown',esc)}},[]);
 function resize(e,side){if(e.button!==0)return;e.preventDefault();const el=e.currentTarget;el.setPointerCapture(e.pointerId)}
 function move(e,side){if(!e.currentTarget.hasPointerCapture(e.pointerId))return;const root=e.currentTarget.closest('[data-product-shell]').getBoundingClientRect();const n=side==='left'?e.clientX-root.left:root.right-e.clientX;(side==='left'?setWidth:setRightWidth)(Math.round(Math.max(side==='left'?208:260,Math.min(side==='left'?320:400,n))))}
 function handle(side){const value=side==='left'?width:rightWidth;return <div className={styles.resize} role="separator" tabIndex={0} aria-label={side==='left'?c.resize:c.resizeRight} aria-orientation="vertical" aria-valuenow={value} aria-valuemin={side==='left'?208:260} aria-valuemax={side==='left'?320:400} onPointerDown={e=>resize(e,side)} onPointerMove={e=>move(e,side)} onKeyDown={e=>{if(!['ArrowLeft','ArrowRight'].includes(e.key))return;e.preventDefault();const delta=(e.key==='ArrowRight'?8:-8)*(side==='left'?1:-1);(side==='left'?setWidth:setRightWidth)(v=>Math.max(side==='left'?208:260,Math.min(side==='left'?320:400,v+delta)))}}/>}
 const entry=w=>{const t=workTarget(w);return <NavItem key={w.id} label={w.name} icon="layers" indent target={t} disabled={!read.isReady()}/>};
 const filtered=workspaces.filter(w=>w.name.toLocaleLowerCase().includes(filter.toLocaleLowerCase()));
 return <div data-product-shell className={styles.shell} inert={Boolean(expired)}>
 <header className={styles.header}><div className={styles.group}>
 <Button variant="ghost" className={styles.brand} onClick={()=>go(R.home.id)}><span className={styles.mark}>B</span>Bescom</Button>
 <Button variant="ghost" onClick={()=>go(R.home.id)} aria-current={route.page===R.home.id?'page':undefined}>{c.home}</Button>
 <details ref={menu} className={styles.menu}><summary>{c.workspaces}<Icon name="down"/></summary><div className={styles.popover}>
 <input className={styles.search} aria-label={c.search} placeholder={c.search} value={filter} onChange={e=>setFilter(e.target.value)}/>
 {read.loading?<p role="status">{common.loading}</p>:read.failure?<p role="alert">{renderMessage(read.failure)} <Button variant="link" onClick={read.refresh}>{common.retry}</Button></p>:<>{filtered.filter(w=>w.kind==='personal').map(entry)}{teams.map(t=><React.Fragment key={t.id}><div className={styles.sectionLabel}>{t.name}</div>{filtered.filter(w=>w.ownerTeamID===t.id).map(entry)}</React.Fragment>)}{!filtered.length&&<p>{c.noMatches}</p>}</>}
 <NavItem label={c.all} icon="layers" target={{page:R.workspaceDirectory.id}}/></div></details>
 <Button variant="ghost" aria-current={isLibrary?'page':undefined} onClick={()=>go(R.library.id)}>{c.library}</Button></div>
 <div className={styles.context}>{selected?.name||team?.name||'Bescom'}</div>
 <div className={styles.group+' '+styles.end}><details ref={newMenu} className={styles.menu}><summary><Icon name="plus"/>{c.newAction}</summary><div className={styles.popover+' '+styles.accountPopover}><NavItem label={c.createPersonal} icon="layers" target={{page:R.personalWorkspace.id}}/><NavItem label={c.createTeam} icon="users" target={{page:R.createTeam.id}}/></div></details><Button variant="ghost" size="icon" aria-label={c.left} aria-pressed={leftOpen} onClick={()=>{setLeft(!leftOpen);setFocus(false)}}><Icon name="left"/></Button><Button variant="ghost" size="icon" aria-label={c.notifications} onClick={()=>go(R.notifications.id)}><Icon name="bell"/></Button>
 <details ref={account} className={styles.menu}><summary><span className={styles.avatar}>{name[0]?.toUpperCase()}</span><span className={styles.accountName}>{name}</span><Icon name="down"/></summary><div className={styles.popover+' '+styles.accountPopover}><strong>{name}</strong><small>{user?.email}</small><NavItem label={c.settings} icon="settings" target={{page:R.account.id}}/><NavItem label={c.profile} icon="user" target={{page:R.profile.id}}/><Button variant="ghost" disabled={busy} onClick={()=>{account.current.open=false;startAccountSwitch()}}>{c.switchAccount}</Button><Button variant="ghost" disabled={busy} onClick={()=>{account.current.open=false;logout()}}>{c.signOut}</Button></div></details></div></header>
 <div className={styles.body} style={{'--left-width':width+'px','--right-width':rightWidth+'px'}}>
 {leftOpen&&<><aside className={styles.sidebar} aria-label={c.workspaces}><details ref={contextMenu} className={styles.scopeMenu}><summary><span className={styles.scopeIcon}>{team?<TeamAvatar name={team.name} color={team.logoColor} size="xs"/>:<Icon name="user"/>}</span><span className={styles.scopeLabel}><strong>{team?.name||c.personal}</strong><small>{c.context}</small></span><Icon name="down"/></summary><div className={styles.scopePopover}><NavItem label={c.personal} icon="user" target={{page:R.personalHome.id}}/>{teams.map(t=><NavItem key={t.id} label={t.name} icon="users" target={{page:R.teamHome.id,teamId:t.id}} disabled={!read.isReady()}/>)}</div></details>{isReader?<><NavItem label={c.home} icon="home" target={{page:R.home.id}}/><div ref={setLeftSlot} className={styles.readerSlot}/></>:<><NavItem label={c.home} icon="home" target={{page:R.home.id}}/><NavItem label={c.all} icon="layers" target={{page:R.workspaceDirectory.id}}/><NavItem label={c.library} icon="library" target={{page:R.library.id}}/></>}
 {isReader?null:isLibrary?<section><div className={styles.sectionLabel}>{c.library}</div><LibraryNavigation/></section>:<><section><div className={styles.sectionLabel}>{c.personal}</div><NavItem label={c.personal} icon="user" target={{page:R.personalHome.id}}/>{workspaces.filter(w=>w.kind==='personal').map(entry)}</section><section><div className={styles.sectionLabel}>{c.teams}</div>{teams.map(t=><details key={t.id} open={route.teamId===t.id||undefined}><summary className={styles.teamSummary}><Icon name="down"/>{t.name}</summary><NavItem label={c.overview} icon="users" target={{page:R.teamHome.id,teamId:t.id}}/>{workspaces.filter(w=>w.ownerTeamID===t.id).map(entry)}</details>)}<NavItem label={c.manage} icon="settings" target={{page:R.workspaces.id}}/></section></>}
 <div className={styles.sidebarEnd}><NavItem label={isReader?c.workspaceSettings:c.settings} icon="settings" target={isReader?{page:R.personalWorkspaceDetail.id,workspaceId:route.workspaceId}:{page:R.account.id}}/></div></aside>{handle('left')}</>}
 <main className={styles.main}><div className={styles.pageToolbar}><div><Icon name={isLibrary?'library':route.page===R.home.id?'home':'layers'}/><span>{title}</span>{selected&&<><Icon name="chevron"/><span>{selected.name}</span></>}</div><div className={styles.group}><Button size="icon" variant="ghost" aria-label={c.right} aria-pressed={rightOpen} onClick={()=>{setRight(!rightOpen);setFocus(false)}}><Icon name="right"/></Button><Button size="icon" variant="ghost" aria-label={focus?c.exitFocus:c.focus} aria-pressed={focus} onClick={()=>setFocus(v=>!v)}><Icon name="focus"/></Button></div></div><div className={styles.feedback}><PageFeedback/></div><Outlet context={{leftSlot,rightSlot,openInspector:()=>{setFocus(false);setRight(true)}}}/></main>
 {rightOpen&&<>{handle('right')}<aside className={styles.inspector} aria-label={c.details}><div className={styles.inspectorHead}><strong>{c.details}</strong><Button variant="ghost" size="icon" aria-label={c.close} onClick={()=>setRight(false)}><Icon name="close"/></Button></div>{isReader?<div ref={setRightSlot} className={styles.readerSlot}/>:selected?<dl><dt>{c.name}</dt><dd>{selected.name}</dd><dt>{c.scope}</dt><dd>{team?.name||c.personal}</dd><dt>{c.role}</dt><dd>{roles[selected.role]||selected.role}</dd></dl>:<p>{c.nextDescription}</p>}</aside></>}
 </div><footer className={styles.footer}><span>Bescom</span><span className={styles.group}><Button size="sm" variant="ghost" aria-label={c.left} aria-pressed={leftOpen} onClick={()=>{setLeft(!leftOpen);setFocus(false)}}><Icon name="left"/></Button><Button size="sm" variant="ghost" aria-label={c.right} aria-pressed={rightOpen} onClick={()=>{setRight(!rightOpen);setFocus(false)}}><Icon name="right"/></Button><Button size="sm" variant="ghost" aria-label={focus?c.exitFocus:c.focus} aria-pressed={focus} onClick={()=>setFocus(v=>!v)}><Icon name="focus"/></Button></span></footer>
 </div>
}
