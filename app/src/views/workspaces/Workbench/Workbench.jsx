import React, { useEffect, useState } from 'react';
import { useAppDispatch } from '~/redux/hooks.ts';
import { recordWorkspaceVisit } from '~/redux/slices/workspaceVisits.slice.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useScopedRead } from '~/hooks/useScopedRead.ts';
import { workspaceService } from '~/services/workspaceService.ts';
import { useOperation } from '~/app/context.js';
import { useResources, useLocale, useDateFormatter } from '~/core/i18n/index.js';
import { Button } from '~/components/ui/Button';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { ReadState } from '../WorkspaceCatalog.jsx';
import s from '../ProductViews.module.css';
import styles from './Workbench.module.css';
import ReaderWorkspace from './ReaderWorkspace.jsx';

export default function Workbench(){
    const route=useNavigation(),scope=useAccountScope(),c=useResources(r=>r.product),roles=useResources(r=>r.roles),common=useResources(r=>r.common);
    const {busy,perform}=useOperation(),dispatch=useAppDispatch();
    const {locale}=useLocale(),formatDate=useDateFormatter(locale);
    const {workspaceId:id,teamId}=route,team=Boolean(teamId);
    function validate(data){
        const w=data.workspace;
        if(w.id!==id||(team?w.kind!=='team'||w.ownerTeamID!==teamId:w.kind!=='personal'||w.ownerUserID!==scope.record.user.id||data.role!=='owner'))throw new Error('unexpected_response');
        return data;
    }
    const meta=useScopedRead({scopeKey:scope.key&&id?JSON.stringify([scope.key,id]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:async({signal})=>validate(await workspaceService.settings(id,scope.record.id,{signal}))});
    const grant=meta.data?.teamAccessExpiresAt;
    const [expiredGrant,setExpiredGrant]=useState(null);
    useEffect(()=>{
        if(!grant)return;
        let timer;
        const check=()=>{clearTimeout(timer);const remaining=Date.parse(grant)-Date.now();if(remaining<=0)setExpiredGrant(grant);else timer=setTimeout(check,Math.min(remaining,2147483647))};
        check();window.addEventListener('focus',check);document.addEventListener('visibilitychange',check);
        return()=>{clearTimeout(timer);window.removeEventListener('focus',check);document.removeEventListener('visibilitychange',check)};
    },[grant]);
    const eligible=Boolean(meta.data&&(!team||(grant&&grant!==expiredGrant&&Date.parse(grant)>Date.now())));
    const work=useScopedRead({scopeKey:eligible?JSON.stringify([scope.key,id,grant]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:async({signal})=>validate(await workspaceService.workspace(id,scope.record.id,{signal}))});
    useEffect(()=>{if(work.data&&eligible&&scope.current())dispatch(recordWorkspaceVisit({id,openedAt:Date.now()}));},[work.data,eligible,id,dispatch]);
    function enter(){if(busy||!meta.isReady())return;void perform(async()=>{await workspaceService.enterWorkspace(id,scope.record.id);if(scope.current())meta.refresh()},undefined,{isCurrent:meta.isReady})}
    function settings(){if(!busy&&scope.current())route.navigate(team?R.teamWorkspaceDetail.id:R.personalWorkspaceDetail.id,{teamId,workspaceId:id})}
    function directory(){if(!busy&&scope.current())route.navigate(team?R.teamHome.id:R.personalHome.id,{teamId})}
    const w=meta.data?.workspace;
    const readerCopy=useResources(r=>r.reader);
    if(!team&&eligible&&work.data)return <ReaderWorkspace key={scope.key} workspace={work.data.workspace} onSettings={settings}/>;
    return <div className={styles.workbench}>
      <div className={styles.tabStrip}><div className={styles.activeTab}><Icon name="layers"/>{c.overview}</div><div className={styles.tabEnd}><Button variant="ghost" size="sm" disabled={busy} onClick={directory}>{c.backToDirectory}</Button></div></div>
      <div className={s.page+' '+styles.canvas}>
        <ReadState read={meta}>
          <header className={s.heading}><div className={styles.titleGroup}><span className={styles.workspaceIcon} data-kind={w?.kind}><Icon name="layers"/></span><div><h1>{w?.name}</h1><p>{w?.tagline||c.overviewDescription}</p></div></div><Button variant="outline" disabled={busy} onClick={settings}><Icon name="settings"/>{c.workspaceSettings}</Button></header>
          {!eligible?<section className={styles.accessPanel}><span className={styles.accessIcon}><Icon name="users"/></span><div><h2>{c.enter}</h2><p>{c.accessDescription}</p></div><Button disabled={busy||!meta.isReady()} onClick={enter}>{c.enter}</Button></section>:
          <ReadState read={work}>
            <section className={styles.accessLine}><span><Icon name="check"/>{c.accessReady}</span>{team&&grant&&<time dateTime={grant}>{formatDate(grant,'dateTime')}</time>}<Button variant="link" disabled={busy||work.loading} onClick={work.refresh}>{common.refresh}</Button></section>
            <dl className={s.metadata}><div><dt>{c.scope}</dt><dd>{team?c.teams:c.personal}</dd></div><div><dt>{c.role}</dt><dd>{roles[work.data?.role]||work.data?.role}</dd></div></dl>
            <section className={styles.start}><span className={styles.kicker}>{c.brandStory}</span><h2>{c.workEmpty}</h2><p>{team?readerCopy.teamLearningUnavailable:c.workDescription}</p><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.library.id)}><Icon name="library"/>{c.explore}</Button></section>
            <section className={s.section}><h2>{c.library}</h2><div className={styles.contentRows}>{[[R.libraryResources,c.resources,c.resourceDescription,'file'],[R.libraryKits,c.kits,c.kitDescription,'layers'],[R.libraryPackages,c.packages,c.packageDescription,'package']].map(([r,label,desc,icon])=><button key={r.id} type="button" disabled={busy} onClick={()=>route.navigate(r.id)}><span className={styles.objectIcon}><Icon name={icon}/></span><span><strong>{label}</strong><small>{desc}</small></span><Icon name="chevron"/></button>)}</div></section>
          </ReadState>}
        </ReadState>
      </div>
    </div>
}
