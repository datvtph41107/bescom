import React,{useState} from 'react';
import { Button } from '~/components/ui/Button';
import { Input } from '~/components/ui/Input';
import LoadingIndicator from '~/components/ui/LoadingIndicator';
import { useResources,renderMessage } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import { Icon,workTarget } from '~/components/navigation/ProductNavigation.jsx';
import s from './ProductViews.module.css';
export function ReadState({read,children}){const common=useResources(r=>r.common);if(read.loading)return <LoadingIndicator variant="skeleton" shape="table" label={common.loading}/>;if(read.failure)return <div role="alert" className="error">{renderMessage(read.failure)} <Button variant="link" onClick={read.refresh}>{common.retry}</Button></div>;return read.data?children:null}
export function WorkspaceCatalog({items,teams,read,emptyAction}){const c=useResources(r=>r.product),roles=useResources(r=>r.roles),route=useNavigation(),busy=useAppSelector(selectBusy);const [filter,setFilter]=useState(''),[grid,setGrid]=useState(false);
const filtered=items.filter(w=>w.name.toLocaleLowerCase().includes(filter.toLocaleLowerCase()));const owner=w=>w.kind==='personal'?c.personal:teams.find(t=>t.id===w.ownerTeamID)?.name||c.teams;
function open(w){if(!read.isReady()||busy)return;const t=workTarget(w);route.navigate(t.page,t)}
if(!items.length)return <div className={s.empty}><Icon name="layers"/><h2>{c.empty}</h2><p>{c.emptyDescription}</p>{emptyAction}</div>;
return <><div className={s.toolbar}><Input type="search" placeholder={c.search} aria-label={c.search} value={filter} onChange={e=>setFilter(e.target.value)}/><Button variant="ghost" size="icon" aria-label={c.list} aria-pressed={!grid} onClick={()=>setGrid(false)}><Icon name="list"/></Button><Button variant="ghost" size="icon" aria-label={c.grid} aria-pressed={grid} onClick={()=>setGrid(true)}><Icon name="grid"/></Button></div>
{!filtered.length?<p role="status">{c.noMatches}</p>:grid?<div className={s.grid}>{filtered.map(w=><article className={s.tileCard} key={w.id}><span className={s.tile} data-kind={w.kind}><Icon name="layers"/></span><strong>{w.name}</strong><span className={s.muted}>{owner(w)}</span><Button variant="outline" disabled={busy||!read.isReady()} onClick={()=>open(w)}>{c.open}</Button></article>)}</div>:<div className={s.tableWrap}><table className={s.table}><thead><tr><th scope="col">{c.name}</th><th scope="col">{c.scope}</th><th scope="col">{c.role}</th><th scope="col">{c.open}</th></tr></thead><tbody>{filtered.map(w=><tr key={w.id}><td><div className={s.identity}><span className={s.tile} data-kind={w.kind}><Icon name="layers"/></span><span>{w.name}</span></div></td><td>{owner(w)}</td><td>{roles[w.role]||w.role}</td><td><Button variant="ghost" disabled={busy||!read.isReady()} onClick={()=>open(w)}>{c.open}<Icon name="chevron"/></Button></td></tr>)}</tbody></table></div>}</>
}