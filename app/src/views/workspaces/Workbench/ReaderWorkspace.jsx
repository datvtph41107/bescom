import React, { useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useOutletContext } from 'react-router-dom';
import { useResources,renderMessage,useLocale,useDateFormatter } from '~/core/i18n/index.js';
import { useOperation } from '~/app/context.js';
import { useAppDispatch,useAppSelector } from '~/redux/hooks.ts';
import { clearFeedback,selectFailure } from '~/redux/slices/operation.slice.ts';
import { useAccountScope } from '~/hooks/useAccountScope.ts';
import { useScopedRead } from '~/hooks/useScopedRead.ts';
import { resourceService } from '~/services/resourceService.ts';
import { isMutationOutcomeUnknown } from '~/core/http/error.ts';
import { Dialog } from '~/components/ui/Dialog';
import { Button } from '~/components/ui/Button';
import { Input,Textarea } from '~/components/ui/Input';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { ReadState } from '../WorkspaceCatalog.jsx';
import styles from './ReaderWorkspace.module.css';
import NavigationSection from '~/layouts/ApplicationLayout/Sidebar/NavigationSection.jsx';

const bytes=value=>new TextEncoder().encode(value).length;
const emptyDraft=Object.freeze({quote:'',body:''});
const languageLabel=(c,lang)=>lang==='en'?c.english:lang==='vi'?c.vietnamese:c.unknownLanguage;
const uniqueQuote=(body,quote)=>{const at=body.indexOf(quote);return !!quote&&at>=0&&body.indexOf(quote,at+1)<0};

export default function ReaderWorkspace({workspace,onSettings}){
    const c=useResources(r=>r.reader),common=useResources(r=>r.common),product=useResources(r=>r.product);
    const {locale}=useLocale(),date=useDateFormatter(locale),scope=useAccountScope(),sid=scope.record.id,wid=workspace.id;
    const {busy,perform}=useOperation(),dispatch=useAppDispatch(),failure=useAppSelector(selectFailure);
    const slots=useOutletContext()||{};
    const [tabs,setTabs]=useState([]),[active,setActive]=useState(null),[drafts,setDrafts]=useState({}),[filter,setFilter]=useState('');
    const [modal,setModal]=useState(null),[title,setTitle]=useState(''),[body,setBody]=useState(''),[language,setLanguage]=useState('en'),[libraryFilter,setLibraryFilter]=useState('');
    const [selectionIssue,setSelectionIssue]=useState(false);
    const doc=useRef(null),selection=useRef(''),dialogTitle=useId();
    const list=useScopedRead({scopeKey:scope.key,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:({signal})=>resourceService.workspaceList(wid,sid,{signal})});
    const items=list.data?.resources||[];
    const validActive=items.some(r=>r.id===active)?active:null;
    const detail=useScopedRead({scopeKey:scope.key&&validActive?JSON.stringify([scope.key,validActive]):null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:({signal})=>resourceService.workspaceResource(wid,validActive,sid,{signal})});
    const library=useScopedRead({scopeKey:modal==='attach'?scope.key:null,isCurrent:scope.current,onInvalidSession:scope.onInvalidSession,read:({signal})=>resourceService.list(sid,{signal})});
    const current=detail.data?.resource,draft=validActive?drafts[validActive]||emptyDraft:emptyDraft;
    const dirty=Object.values(drafts).some(d=>d.body.trim()||d.quote)||!!(modal==='new'&&(title.trim()||body.trim()));
    useEffect(()=>{if(!dirty)return;const warn=e=>{e.preventDefault();e.returnValue=''};window.addEventListener('beforeunload',warn);return()=>window.removeEventListener('beforeunload',warn)},[dirty]);
    function open(id){if(busy||!scope.current())return;setTabs(old=>old.includes(id)?old:[...old,id]);setActive(id);selection.current='';setSelectionIssue(false)}
    function close(id){
        if(busy)return;
        const d=drafts[id];if(d&&(d.body.trim()||d.quote)&&!window.confirm(c.discardDraft))return;
        const next=tabs.filter(t=>t!==id);setTabs(next);setDrafts(old=>{const copy={...old};delete copy[id];return copy});
        if(active===id)setActive(next.at(-1)||null);
    }
    function changeDraft(next){if(validActive)setDrafts(old=>({...old,[validActive]:{...(old[validActive]||emptyDraft),...next}}))}
    function openModal(kind){if(busy||!list.isReady())return;dispatch(clearFeedback());setTitle('');setBody('');setLanguage('en');setLibraryFilter('');setModal(kind)}
    function cancelModal(){if(busy)return;if(modal==='new'&&(title.trim()||body.trim())&&!window.confirm(c.discardDraft))return;setModal(null)}
    function reconcile(error,read){if(scope.current()&&isMutationOutcomeUnknown(error))read.refresh()}
    function create(event){
        event.preventDefault();if(busy||!list.isReady()||!title.trim()||Array.from(title.trim()).length>100||!body.trim()||bytes(body)>6000)return;
        void perform(async()=>{try{
            const result=await resourceService.create(wid,{title:title.trim(),body,language},sid);
            if(scope.current()){setModal(null);setTitle('');setBody('');open(result.id);list.refresh()}
        }catch(error){reconcile(error,list);throw error}},undefined,{isCurrent:list.isReady});
    }
    function attach(id){
        if(busy||!list.isReady()||!library.isReady())return;
        void perform(async()=>{try{await resourceService.attach(wid,id,sid);if(scope.current()){setModal(null);open(id);list.refresh()}}
        catch(error){reconcile(error,list);throw error}},undefined,{isCurrent:()=>list.isReady()&&library.isReady()});
    }
    function readSelection(){
        const sel=window.getSelection();const node=doc.current;
        if(node&&sel?.anchorNode&&sel.focusNode&&node.contains(sel.anchorNode)&&node.contains(sel.focusNode))selection.current=sel.toString();
    }
    function capture(){
        if(busy||!current||!detail.isReady())return;
        readSelection();
        const quote=selection.current;
        if(bytes(quote)>1000||!uniqueQuote(current.body,quote)){setSelectionIssue(true);return}
        changeDraft({quote});setSelectionIssue(false);slots.openInspector?.();
    }
    function save(event){
        event.preventDefault();if(busy||!detail.isReady()||!draft.body.trim()||bytes(draft.body)>2000)return;
        const id=validActive;
        void perform(async()=>{try{await resourceService.addNote(wid,id,{quote:draft.quote,body:draft.body},sid);if(scope.current()){setDrafts(old=>({...old,[id]:emptyDraft}));detail.refresh()}}
        catch(error){reconcile(error,detail);throw error}},undefined,{isCurrent:detail.isReady});
    }
    function removeNote(id){
        if(busy||!detail.isReady()||!window.confirm(c.deleteNoteConfirm))return;
        void perform(async()=>{try{await resourceService.removeNote(wid,validActive,id,sid);if(scope.current())detail.refresh()}
        catch(error){reconcile(error,detail);throw error}},undefined,{isCurrent:detail.isReady});
    }
    function detach(){
        if(busy||!detail.isReady()||!window.confirm(c.detachConfirm))return;
        if((draft.body.trim()||draft.quote)&&!window.confirm(c.discardDraft))return;
        const id=validActive;
        void perform(async()=>{try{await resourceService.detach(wid,id,sid);if(scope.current()){setTabs(old=>old.filter(t=>t!==id));setActive(null);setDrafts(old=>{const next={...old};delete next[id];return next});list.refresh()}}
        catch(error){reconcile(error,list);throw error}},undefined,{isCurrent:detail.isReady});
    }
    const matching=items.filter(r=>r.title.toLocaleLowerCase().includes(filter.trim().toLocaleLowerCase()));
    const sidebar=<div className={styles.tree}>
        <Button className={styles.treeItem} variant="ghost" aria-current={!active?'page':undefined} disabled={busy} onClick={()=>setActive(null)}><Icon name="home"/>{c.overview}</Button>
        <NavigationSection label={c.reader} action={<Button variant="ghost" size="icon" className={styles.treeAction} aria-label={c.newResource} title={c.newResource} disabled={busy||!list.isReady()} onClick={()=>openModal('new')}><Icon name="plus"/></Button>}>
            <div className={styles.treeSearch}><Icon name="search"/><Input type="search" value={filter} onChange={e=>setFilter(e.target.value)} placeholder={c.searchResources} aria-label={c.searchResources}/></div>
            <ReadState read={list}>
                {matching.map(r=>{const d=drafts[r.id];return <Button key={r.id} className={styles.treeItem} variant="ghost" title={r.title} aria-current={active===r.id?'page':undefined} disabled={busy||!list.isReady()} onClick={()=>open(r.id)}><Icon name="file"/><span>{r.title}</span>{(d?.body||d?.quote)&&<span className={styles.dirtyDot} title={c.draft} aria-label={c.draft}>•</span>}</Button>})}
                {!matching.length&&<small className={styles.treeEmpty}>{items.length?product.noResourceMatches:c.noResources}</small>}
            </ReadState>
            <Button className={styles.treeItem+' '+styles.treeLink} variant="ghost" disabled={busy||!list.isReady()} onClick={()=>openModal('attach')}><Icon name="library"/><span>{c.attachResource}</span></Button>
        </NavigationSection>
    </div>;
    const inspector=<div className={styles.notes}><h2>{c.annotation}</h2>{!validActive?<p>{c.selectResource}</p>:<ReadState read={detail}><span className={styles.private}>{c.privateOnly}</span><form className={styles.noteForm} onSubmit={save}>
        {draft.quote&&<div className={styles.quote}><small>{c.quote}</small><blockquote>{draft.quote}</blockquote><Button variant="link" size="sm" disabled={busy} onClick={()=>changeDraft({quote:''})}>{c.clearQuote}</Button></div>}
        <label htmlFor={dialogTitle+'-note'}>{c.noteBody}</label><Textarea id={dialogTitle+'-note'} rows={5} value={draft.body} onChange={e=>changeDraft({body:e.target.value})} placeholder={c.notePlaceholder} disabled={busy}/>
        <small>{c.noteLimits} · {bytes(draft.body)}/2000 {draft.body.trim()||draft.quote?' · '+c.draft:''}</small><Button type="submit" disabled={busy||!detail.isReady()||!draft.body.trim()||bytes(draft.body)>2000}>{c.saveNote}</Button>
        {failure&&<p role="alert" className={styles.error}>{renderMessage(failure)}</p>}
      </form><h3>{c.savedNotes} · {detail.data?.notes.length||0}</h3>{detail.data?.notes.map(n=><article className={styles.savedNote} key={n.id}>{n.quote&&<blockquote>{n.quote}</blockquote>}<p>{n.body}</p><div><time dateTime={n.createdAt}>{date(n.createdAt,'dateTime')}</time><Button variant="ghost" size="sm" disabled={busy} onClick={()=>removeNote(n.id)}>{c.deleteNote}</Button></div></article>)}{!detail.data?.notes.length&&<p>{c.noNotes}</p>}</ReadState>}</div>;
    return <div className={styles.reader}>
      {slots.leftSlot&&createPortal(sidebar,slots.leftSlot)}{slots.rightSlot&&createPortal(inspector,slots.rightSlot)}
      <div className={styles.tabs}><Button variant="ghost" className={styles.tab} aria-current={!active?'page':undefined} disabled={busy} onClick={()=>setActive(null)}><Icon name="home"/>{c.overview}</Button>{tabs.map(id=>{const resource=items.find(r=>r.id===id);if(!resource)return null;const d=drafts[id];return <div className={styles.tabGroup} key={id} data-active={active===id||undefined}><Button variant="ghost" className={styles.tab} aria-current={active===id?'page':undefined} disabled={busy} onClick={()=>open(id)}><Icon name="file"/><span>{resource.title}</span>{(d?.body||d?.quote)&&<span title={c.draft}>•</span>}</Button><Button variant="ghost" size="icon" title={c.closeTab} aria-label={c.closeTab+': '+resource.title} disabled={busy} onClick={()=>close(id)}><Icon name="close"/></Button></div>})}<Button variant="ghost" size="icon" aria-label={c.newResource} disabled={busy||!list.isReady()} onClick={()=>openModal('new')}><Icon name="plus"/></Button></div>
      <div className={styles.toolbar}><div><span>{workspace.name}</span><Icon name="chevron"/><span>{current?.title||c.reader}</span></div><div><Button size="sm" variant="outline" disabled={busy||!list.isReady()} onClick={()=>openModal('attach')}><Icon name="library"/>{c.attachResource}</Button><Button size="sm" variant="ghost" disabled={busy} onClick={onSettings}><Icon name="settings"/></Button></div></div>
      <ReadState read={list}>{!validActive?<div className={styles.overview}><span className={styles.eyebrow}>{product.brandStory}</span><h1>{workspace.name}</h1><p>{c.readerDescription}</p><div className={styles.startActions}><Button disabled={busy} onClick={()=>openModal('new')}><Icon name="plus"/>{c.newResource}</Button><Button variant="outline" disabled={busy} onClick={()=>openModal('attach')}>{c.attachResource}</Button></div><h2>{c.myResources}</h2>{items.length?items.map(r=><button type="button" className={styles.resourceRow} key={r.id} disabled={busy} onClick={()=>open(r.id)}><span className={styles.resourceIcon}><Icon name="file"/></span><span><strong>{r.title}</strong><small>{languageLabel(c,r.language)} · {c.version} {r.version}</small></span><Icon name="chevron"/></button>):<div className={styles.empty}><Icon name="file"/><h3>{c.noResources}</h3><p>{c.noResourcesDescription}</p></div>}</div>:<ReadState read={detail}><div className={styles.documentTools}><Button variant="outline" size="sm" disabled={busy} onPointerDown={readSelection} onClick={capture}><Icon name="plus"/>{c.captureSelection}</Button><Button variant="ghost" size="sm" disabled={busy} onClick={()=>slots.openInspector?.()}><Icon name="right"/>{c.annotation}</Button><Button variant="ghost" size="sm" disabled={busy} onClick={detach}>{c.detach}</Button></div>{selectionIssue&&<p className={styles.selectionIssue} role="alert">{c.selectionInvalid}</p>}<article className={styles.document}><div className={styles.eyebrow}>{c.resourceKind} · {languageLabel(c,current?.language)} · {c.version} 1</div><h1>{current?.title}</h1><p className={styles.byline}>{c.privateOnly}</p><div ref={doc} className={styles.source} onMouseUp={readSelection} onKeyUp={readSelection}>{current?.body}</div><footer>{c.selectPassage}</footer></article></ReadState>}</ReadState>
      {modal&&<Dialog aria-labelledby={dialogTitle} onCancel={cancelModal} className={styles.dialog}><header><div><h2 id={dialogTitle}>{modal==='new'?c.newResource:c.chooseResource}</h2><p>{modal==='new'?c.sourceRights:c.myResourcesDescription}</p></div><Button variant="ghost" size="icon" disabled={busy} aria-label={c.close} onClick={cancelModal}><Icon name="close"/></Button></header>
        {failure&&<p role="alert" className={styles.error}>{renderMessage(failure)}</p>}
        {modal==='new'?<form onSubmit={create} className={styles.form}><label>{c.resourceTitle}<Input data-dialog-initial-focus value={title} onChange={e=>setTitle(e.target.value)} maxLength={100} required disabled={busy}/></label><label>{c.sourceLanguage}<select value={language} onChange={e=>setLanguage(e.target.value)} disabled={busy}><option value="en">{c.english}</option><option value="vi">{c.vietnamese}</option><option value="und">{c.unknownLanguage}</option></select></label><label>{c.sourceText}<Textarea rows={10} value={body} onChange={e=>setBody(e.target.value)} required disabled={busy}/></label><small>{c.resourceLimits} · {bytes(body)}/6000</small><div className={styles.dialogActions}><Button variant="outline" disabled={busy} onClick={cancelModal}>{common.cancel}</Button><Button type="submit" loading={busy} disabled={!list.isReady()||!title.trim()||!body.trim()||bytes(body)>6000}>{c.createAndOpen}</Button></div></form>:<><Input type="search" data-dialog-initial-focus value={libraryFilter} onChange={e=>setLibraryFilter(e.target.value)} placeholder={c.searchResources} aria-label={c.searchResources}/><ReadState read={library}><div className={styles.libraryList}>{library.data?.resources.filter(r=>!items.some(w=>w.id===r.id)&&r.title.toLocaleLowerCase().includes(libraryFilter.trim().toLocaleLowerCase())).map(r=><button type="button" key={r.id} className={styles.resourceRow} disabled={busy||!library.isReady()||!list.isReady()} onClick={()=>attach(r.id)}><Icon name="file"/><span>{r.title}</span><Icon name="plus"/></button>)}{!library.data?.resources.some(r=>!items.some(w=>w.id===r.id)&&r.title.toLocaleLowerCase().includes(libraryFilter.trim().toLocaleLowerCase()))&&<p>{c.noResources}</p>}</div></ReadState></>}
      </Dialog>}
    </div>;
}
