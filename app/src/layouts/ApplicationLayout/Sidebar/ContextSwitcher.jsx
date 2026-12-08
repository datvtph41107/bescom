import React,{useEffect,useId,useRef,useState} from 'react';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { TeamAvatar } from '~/components/team/TeamAvatar';
import { Button } from '~/components/ui/Button';
import { useResources,renderMessage } from '~/core/i18n/index.js';
import styles from './Sidebar.module.css';

export default function ContextSwitcher({owner,workspace,working,teamId,teams,read,busy,visible,revision,onChoose,onCreate,onManage}) {
    const c=useResources(r=>r.product),common=useResources(r=>r.common);
    const trigger=useRef(null),menu=useRef(null),id=useId();
    const [open,setOpen]=useState(false);
    function close(restore=false){
        const el=menu.current;
        if(el?.matches(':popover-open'))el.hidePopover();
        if(restore)trigger.current?.focus();
    }
    useEffect(()=>{close()},[revision,visible]);
    useEffect(()=>{
        if(!open)return;
        const resize=()=>close();
        window.addEventListener('resize',resize);
        return()=>window.removeEventListener('resize',resize);
    },[open]);
    function position(){
        const el=menu.current,a=trigger.current;
        if(!el||!a||busy)return;
        if(el.matches(':popover-open'))return;
        const rect=a.getBoundingClientRect();
        const width=Math.min(300,window.innerWidth-16);
        el.style.left=Math.max(8,Math.min(rect.left,window.innerWidth-width-8))+'px';
        el.style.top=(rect.bottom+6)+'px';
        el.style.width=width+'px';
        el.style.maxHeight=Math.max(100,window.innerHeight-rect.bottom-14)+'px';
    }
    function choose(id){if(busy||(id&&!read.isReady()))return;close();onChoose(id)}
    const identity=(item)=>item?<TeamAvatar name={item.name} color={item.logoColor} size="xs"/>:<span className={styles.personalMark}><Icon name="user"/></span>;
    const title=working?(workspace?.name||c.workspaces):(teamId?(owner?.name||c.teams):c.personal);
    const subtitle=working?(teamId?(owner?.name||c.teams):c.personalWorkspaceLabel):(teamId?c.teamLabel:c.personalDescription);
    return <div className={styles.context}>
        <button ref={trigger} type="button" className={styles.contextTrigger} aria-label={c.context+': '+title} aria-expanded={open} aria-controls={id} disabled={busy} popoverTarget={id} onClick={position}>
            <span className={styles.identity}>{working?<span className={styles.workspaceMark}><Icon name="layers"/></span>:identity(owner)}</span>
            <span className={styles.identityText}><strong title={title}>{title}</strong><small title={subtitle}>{subtitle}</small></span>
            <Icon name="switch"/>
        </button>
        <div ref={menu} id={id} popover="auto" className={styles.contextPopover} aria-label={c.context} onToggle={e=>{const el=e.currentTarget;const next=el.matches(':popover-open');setOpen(next);if(next)(el.querySelector('[aria-current="true"]:not(:disabled)')||el.querySelector('button:not(:disabled)'))?.focus({preventScroll:true})}} onKeyDown={e=>{if(e.key==='Escape'){e.preventDefault();e.stopPropagation();close(true)}}}>
            <div className={styles.popoverLabel}>{c.yourSpaces}</div>
            <button className={styles.choice} type="button" disabled={busy} aria-current={!teamId?'true':undefined} onClick={()=>choose(null)}>
                {identity(null)}<span className={styles.choiceText}>{c.personal}</span>{!teamId&&<Icon name="check"/>}
            </button>
            <div className={styles.popoverLabel}>{c.teams}</div>
            {read.loading?<p className={styles.message} role="status">{common.loading}</p>:read.failure?<p className={styles.message} role="alert">{renderMessage(read.failure)} <Button variant="link" disabled={busy} onClick={read.refresh}>{common.retry}</Button></p>:teams.length?teams.map(t=><button key={t.id} type="button" className={styles.choice} disabled={busy||!read.isReady()} aria-current={teamId===t.id?'true':undefined} onClick={()=>choose(t.id)}>{identity(t)}<span className={styles.choiceText} title={t.name}>{t.name}</span>{teamId===t.id&&<Icon name="check"/>}</button>):<p className={styles.message}>{c.noTeams}</p>}
            <div className={styles.menuDivider}/>
            <button className={styles.choice} type="button" disabled={busy} onClick={()=>{close();onCreate()}}><Icon name="plus"/><span>{c.createTeam}</span></button>
            <button className={styles.choice} type="button" disabled={busy} onClick={()=>{close();onManage()}}><Icon name="users"/><span>{c.manageTeams}</span></button>
        </div>
    </div>;
}
