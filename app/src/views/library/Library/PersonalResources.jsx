import React,{useId,useState} from 'react';
import { useResources,renderMessage,useLocale,useDateFormatter } from '~/core/i18n/index.js';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useScopedRead } from '~/hooks/useScopedRead.ts';
import { useWorkspaceList } from '~/hooks/useWorkspaceList.ts';
import { useOperation } from '~/app/context.js';
import { useAppDispatch,useAppSelector } from '~/redux/hooks.ts';
import { clearFeedback,selectFailure } from '~/redux/slices/operation.slice.ts';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { resourceService } from '~/services/resourceService.ts';
import { isMutationOutcomeUnknown } from '~/core/http/error.ts';
import { Button } from '~/components/ui/Button';
import { Input } from '~/components/ui/Input';
import { Dialog } from '~/components/ui/Dialog';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { ReadState } from '~/views/workspaces/WorkspaceCatalog.jsx';
import styles from './PersonalResources.module.css';

export default function PersonalResources(){
    const c=useResources(r=>r.reader),p=useResources(r=>r.product),common=useResources(r=>r.common);
    const {locale}=useLocale(),formatDate=useDateFormatter(locale);
    const scope=useAccountScope(),sid=scope.record.id,route=useNavigation(),{busy,perform}=useOperation(),dispatch=useAppDispatch(),failure=useAppSelector(selectFailure);
    const [filter,setFilter]=useState(''),[grid,setGrid]=useState(false),[selected,setSelected]=useState(null),[target,setTarget]=useState('');
    const id=useId();
    const list=useScopedRead({scopeKey:scope.key,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:({signal})=>resourceService.list(sid,{signal})});
    const items=list.data?.resources||[];
    const detail=useScopedRead({scopeKey:scope.key&&selected?JSON.stringify([scope.key,selected]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:({signal})=>resourceService.own(selected,sid,{signal})});
    const catalog=useWorkspaceList(scope,Boolean(selected));
    const spaces=(catalog.data?.workspaces||[]).filter(w=>w.kind==='personal');
    const filtered=items.filter(r=>r.title.toLocaleLowerCase().includes(filter.trim().toLocaleLowerCase()));
    const language=l=>l==='en'?c.english:l==='vi'?c.vietnamese:c.unknownLanguage;
    function preview(rid){if(busy||!list.isReady())return;dispatch(clearFeedback());setSelected(rid);setTarget('')}
    function close(){if(!busy)setSelected(null)}
    function attach(){
        if(busy||!detail.isReady()||!catalog.isReady()||!spaces.some(w=>w.id===target))return;
        const wid=target,rid=selected;
        void perform(async()=>{
            await resourceService.attach(wid,rid,sid);
            if(scope.current())route.navigate(R.personalWork.id,{workspaceId:wid});
        },undefined,{isCurrent:()=>detail.isReady()&&catalog.isReady()});
    }
    function remove(){
        if(busy||!detail.isReady()||!window.confirm(c.deleteResourceConfirm))return;
        const rid=selected;
        void perform(async()=>{try{await resourceService.remove(rid,sid);if(scope.current()){setSelected(null);list.refresh()}}
        catch(error){if(scope.current()&&isMutationOutcomeUnknown(error)){list.refresh();detail.refresh()}throw error}},undefined,{isCurrent:detail.isReady});
    }
    return <section className={styles.resources}>
        <header><div><h2>{c.myResources}</h2><p>{c.myResourcesDescription}</p></div><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.personalHome.id)}>{c.openReader}<Icon name="arrow"/></Button></header>
        <ReadState read={list}>
            {items.length>0?<><div className={styles.toolbar}><Input type="search" placeholder={c.searchResources} aria-label={c.searchResources} value={filter} onChange={e=>setFilter(e.target.value)}/><span/><Button variant="ghost" size="icon" aria-pressed={!grid} aria-label={p.list} onClick={()=>setGrid(false)}><Icon name="list"/></Button><Button variant="ghost" size="icon" aria-pressed={grid} aria-label={p.grid} onClick={()=>setGrid(true)}><Icon name="grid"/></Button></div>
            {!filtered.length?<div className={styles.empty}><p>{p.noMatches}</p><Button variant="link" onClick={()=>setFilter('')}>{c.clearFilter}</Button></div>:grid?<div className={styles.grid}>{filtered.map(r=><button type="button" key={r.id} className={styles.card} disabled={busy||!list.isReady()} onClick={()=>preview(r.id)}><div className={styles.cover}><div><small>{c.resourceKind}</small><strong>{r.title}</strong><i/><i/></div></div><strong>{r.title}</strong><small>{language(r.language)} · {c.version} {r.version}</small></button>)}</div>:<div className={styles.tableWrap}><table><thead><tr><th>{c.resourceTitle}</th><th>{c.sourceLanguage}</th><th>{p.preview}</th></tr></thead><tbody>{filtered.map(r=><tr key={r.id}><td><button type="button" disabled={busy||!list.isReady()} onClick={()=>preview(r.id)}><span className={styles.icon}><Icon name="file"/></span><span>{r.title}</span></button></td><td>{language(r.language)}</td><td><Button variant="ghost" size="sm" disabled={busy||!list.isReady()} onClick={()=>preview(r.id)}>{p.preview}<Icon name="chevron"/></Button></td></tr>)}</tbody></table></div>}</>:<div className={styles.empty}><Icon name="library"/><h3>{c.noResources}</h3><p>{c.noResourcesDescription}</p><Button disabled={busy} onClick={()=>route.navigate(R.personalHome.id)}>{c.openReader}</Button></div>}
        </ReadState>
        {selected&&<Dialog className={styles.dialog} aria-labelledby={id} onCancel={close}>
            <header><h2 id={id}>{p.preview}</h2><Button data-dialog-initial-focus variant="ghost" size="icon" aria-label={c.close} onClick={close} disabled={busy}><Icon name="close"/></Button></header>
            {failure&&<p role="alert" className={styles.error}>{renderMessage(failure)}</p>}
            <ReadState read={detail}>
                <div className={styles.preview}><small>{c.resourceKind} · {language(detail.data?.language)} · {c.version} 1</small><h3>{detail.data?.title}</h3><small>{formatDate(detail.data?.createdAt,'date')}</small><div>{detail.data?.body}</div></div>
                <section className={styles.attach}><h3>{c.addToWorkspace}</h3><ReadState read={catalog}>
                  {spaces.length?<><label htmlFor={id+'-space'}>{c.chooseWorkspace}</label><select id={id+'-space'} value={target} disabled={busy} onChange={e=>setTarget(e.target.value)}><option value="">{c.chooseWorkspace}</option>{spaces.map(w=><option key={w.id} value={w.id}>{w.name}</option>)}</select><Button disabled={busy||!target||!catalog.isReady()} onClick={attach}>{c.addToWorkspace}</Button></>:<p>{c.chooseWorkspaceEmpty}</p>}
                </ReadState></section>
                <div className={styles.dialogActions}><Button variant="ghost" disabled={busy} onClick={remove}>{c.deleteResource}</Button><Button variant="outline" disabled={busy} onClick={close}>{common.cancel}</Button></div>
            </ReadState>
        </Dialog>}
    </section>;
}
