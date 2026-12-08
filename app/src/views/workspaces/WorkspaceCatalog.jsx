import React, { useEffect, useRef, useState, useId } from 'react';
import { Button } from '~/components/ui/Button';
import { Input } from '~/components/ui/Input';
import { Dialog } from '~/components/ui/Dialog';
import LoadingIndicator from '~/components/ui/LoadingIndicator';
import { useResources, renderMessage } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useAppSelector, useAppDispatch } from '~/redux/hooks.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { selectWorkspaceVisits, toggleWorkspaceFavorite } from '~/redux/slices/workspaceVisits.slice.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { Icon, workTarget } from '~/components/navigation/ProductNavigation.jsx';
import s from './ProductViews.module.css';

export function ReadState({read, children}) {
    const common = useResources(r => r.common);
    if (read.loading) return <LoadingIndicator variant="skeleton" shape="table" label={common.loading}/>;
    if (read.failure) return <div role="alert" className="error">{renderMessage(read.failure)} <Button variant="link" onClick={read.refresh}>{common.retry}</Button></div>;
    return read.data ? children : null;
}

function ObjectIdentity({workspace}) {
    return <div className={s.identity}><span className={s.tile} data-kind={workspace.kind}><Icon name="layers"/></span><span className={s.objectName}><strong>{workspace.name}</strong>{workspace.tagline && <small>{workspace.tagline}</small>}</span></div>;
}

function RowActions({workspace, disabled, onOpen, onPreview, onSettings, favorite, onFavorite}) {
    const c = useResources(r => r.product);
    const menu = useRef(null);
    useEffect(() => {
        const dismiss = event => { if (menu.current?.open && !menu.current.contains(event.target)) menu.current.open = false; };
        document.addEventListener('pointerdown', dismiss);
        return () => document.removeEventListener('pointerdown', dismiss);
    }, []);
    function act(action) { if (disabled) return; menu.current.open = false; action(); }
    return <details ref={menu} className={s.rowMenu} onKeyDown={e => {
        if (e.key === 'Escape' && menu.current.open) { e.stopPropagation(); menu.current.open = false; menu.current.querySelector('summary')?.focus(); }
    }}>
        <summary aria-label={c.moreActions + ': ' + workspace.name} aria-disabled={disabled||undefined} onClick={e => {if(disabled)e.preventDefault()}}><Icon name="more"/></summary>
        <div className={s.rowPopover}>
            <Button variant="ghost" disabled={disabled} onClick={() => act(onOpen)}><Icon name="arrow"/>{c.open}</Button>
            <Button variant="ghost" disabled={disabled} onClick={() => act(onPreview)}><Icon name="right"/>{c.preview}</Button>
            <Button variant="ghost" disabled={disabled} onClick={() => act(onFavorite)}><Icon name="star"/>{favorite ? c.removeFavorite : c.addFavorite}</Button>
            <Button variant="ghost" disabled={disabled} onClick={() => act(onSettings)}><Icon name="settings"/>{c.workspaceSettings}</Button>
        </div>
    </details>;
}

export function WorkspaceCatalog({items, teams, read, emptyAction}) {
    const c=useResources(r=>r.product), roles=useResources(r=>r.roles), common=useResources(r=>r.common);
    const route=useNavigation(), busy=useAppSelector(selectBusy), visits=useAppSelector(selectWorkspaceVisits), dispatch=useAppDispatch();
    const [filter,setFilter]=useState(''), [grid,setGrid]=useState(false), [sort,setSort]=useState('asc'), [ownerFilter,setOwnerFilter]=useState('all'), [onlyFavorites,setOnlyFavorites]=useState(false), [previewId,setPreviewId]=useState(null);
    const titleId=useId();
    const owner=w=>w.kind==='personal'?c.personal:teams.find(t=>t.id===w.ownerTeamID)?.name||c.teams;
    const disabled=busy||!read.isReady();
    const preview=items.find(w=>w.id===previewId);
    const availableOwners=new Set(items.map(w=>w.ownerTeamID||'personal'));
    const effectiveOwner=availableOwners.has(ownerFilter)?ownerFilter:'all';
    const filtered=items.filter(w=>w.name.toLocaleLowerCase().includes(filter.trim().toLocaleLowerCase())&&(effectiveOwner==='all'||(w.ownerTeamID||'personal')===effectiveOwner)&&(!onlyFavorites||visits.favorites.includes(w.id))).sort((a,b)=>a.name.localeCompare(b.name)*(sort==='asc'?1:-1));
    function open(w){if(busy||!read.isReady())return;const t=workTarget(w);route.navigate(t.page,t)}
    function settings(w){if(busy||!read.isReady())return;route.navigate(w.kind==='personal'?R.personalWorkspaceDetail.id:R.teamWorkspaceDetail.id,{teamId:w.ownerTeamID,workspaceId:w.id})}
    function favorite(w){if(!busy&&read.isReady())dispatch(toggleWorkspaceFavorite(w.id))}
    const actions=w=><RowActions workspace={w} disabled={disabled} favorite={visits.favorites.includes(w.id)} onOpen={()=>open(w)} onPreview={()=>setPreviewId(w.id)} onFavorite={()=>favorite(w)} onSettings={()=>settings(w)}/>;
    if(!items.length)return <div className={s.empty}><Icon name="layers"/><h2>{c.empty}</h2><p>{c.emptyDescription}</p>{emptyAction}</div>;
    return <>
      <div className={s.toolbar}>
        <Input type="search" placeholder={c.search} aria-label={c.search} value={filter} onChange={e=>setFilter(e.target.value)}/>
        {availableOwners.size>1&&<select className={s.filterControl} aria-label={c.scope} value={effectiveOwner} onChange={e=>setOwnerFilter(e.target.value)}><option value="all">{c.allScopes}</option>{availableOwners.has('personal')&&<option value="personal">{c.personal}</option>}{teams.filter(t=>availableOwners.has(t.id)).map(t=><option key={t.id} value={t.id}>{t.name}</option>)}</select>}
        <select className={s.filterControl} aria-label={c.sortBy} value={sort} onChange={e=>setSort(e.target.value)}><option value="asc">{c.nameAscending}</option><option value="desc">{c.nameDescending}</option></select>
        <Button variant="ghost" size="sm" aria-pressed={onlyFavorites} onClick={()=>setOnlyFavorites(v=>!v)}><Icon name="star"/>{c.favorites}</Button>
        <span className={s.toolbarSpacer}/>
        <Button variant="ghost" size="icon" aria-label={c.list} aria-pressed={!grid} onClick={()=>setGrid(false)}><Icon name="list"/></Button>
        <Button variant="ghost" size="icon" aria-label={c.grid} aria-pressed={grid} onClick={()=>setGrid(true)}><Icon name="grid"/></Button>
      </div>
      {!filtered.length?<p className={s.empty} role="status">{onlyFavorites&&!filter?c.favoritesEmpty:c.noMatches}</p>:grid?<div className={s.grid}>{filtered.map(w=><article className={s.tileCard} key={w.id}><button className={s.workspaceCover} data-kind={w.kind} disabled={disabled} onClick={()=>open(w)} aria-label={c.open+': '+w.name}><Icon name="layers"/></button><div className={s.cardMeta}><ObjectIdentity workspace={w}/>{actions(w)}</div><span className={s.muted}>{owner(w)} · {roles[w.role]||w.role}</span></article>)}</div>:<div className={s.tableWrap}><table className={s.table}><thead><tr><th scope="col">{c.name}</th><th scope="col">{c.scope}</th><th scope="col">{c.role}</th><th scope="col"><span className={s.srOnly}>{c.moreActions}</span></th></tr></thead><tbody>{filtered.map(w=><tr key={w.id}><td><button className={s.objectButton} disabled={disabled} onClick={()=>open(w)}><ObjectIdentity workspace={w}/></button></td><td>{owner(w)}</td><td>{roles[w.role]||w.role}</td><td><div className={s.rowControls}><Button variant="ghost" size="icon" aria-pressed={visits.favorites.includes(w.id)} aria-label={visits.favorites.includes(w.id)?c.removeFavorite:c.addFavorite} disabled={disabled} onClick={()=>favorite(w)}><Icon name="star"/></Button>{actions(w)}</div></td></tr>)}</tbody></table></div>}
      {preview&&<Dialog aria-labelledby={titleId} onCancel={()=>setPreviewId(null)} className={s.previewDialog}><div className={s.heading}><ObjectIdentity workspace={preview}/><Button variant="ghost" size="icon" aria-label={common.close} data-dialog-initial-focus onClick={()=>setPreviewId(null)}><Icon name="close"/></Button></div><h2 id={titleId}>{c.preview}</h2><dl className={s.metadata}><div><dt>{c.scope}</dt><dd>{owner(preview)}</dd></div><div><dt>{c.role}</dt><dd>{roles[preview.role]||preview.role}</dd></div></dl><p>{preview.tagline||c.noDescription}</p><div className={s.actions}><Button disabled={disabled} onClick={()=>open(preview)}>{c.open}</Button><Button variant="outline" disabled={disabled} onClick={()=>settings(preview)}>{c.workspaceSettings}</Button></div></Dialog>}
    </>;
}
