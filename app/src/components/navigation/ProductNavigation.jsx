import React from 'react';
import { routePrivate as R } from '~/config/routes.config.ts';
import { Button } from '~/components/ui/Button';
import { useNavigation } from '~/routes/navigation.context.ts';
import { useResources } from '~/core/i18n/index.js';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import styles from './ProductNavigation.module.css';

const paths={home:<><path d="m3 10 9-7 9 7v10H3z"/><path d="M9 20v-7h6v7"/></>,layers:<><path d="m12 3 9 5-9 5-9-5zM3 12l9 5 9-5M3 16l9 5 9-5"/></>,library:<><rect x="4" y="4" width="5" height="16" rx="1"/><rect x="10" y="4" width="5" height="16" rx="1"/><path d="m17 4 4 15"/></>,user:<><circle cx="12" cy="8" r="4"/><path d="M4 21v-2a8 8 0 0 1 16 0v2"/></>,users:<><circle cx="9" cy="8" r="3"/><path d="M2 20v-2a7 7 0 0 1 14 0v2M17 5a3 3 0 0 1 0 6M18 14a5 5 0 0 1 4 6"/></>,file:<><path d="M5 3h9l5 5v13H5zM14 3v6h5M8 13h8M8 17h8"/></>,package:<><rect x="4" y="5" width="16" height="15" rx="2"/><path d="M4 10h16M10 5v5"/></>,chevron:<path d="m9 6 6 6-6 6"/>,down:<path d="m6 9 6 6 6-6"/>,left:<><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/></>,right:<><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/></>,focus:<path d="M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5"/>,settings:<><circle cx="12" cy="12" r="3"/><path d="m10 3-1 3-3 1-3 3 3 2-1 4 4 1 1 4h4l1-4 4-1-1-4 3-2-3-3-3-1-1-3z"/></>,bell:<><path d="M5 17h14l-2-4V9A5 5 0 0 0 7 9v4zM10 21h4"/></>,search:<><circle cx="10" cy="10" r="6"/><path d="m15 15 5 5"/></>,plus:<path d="M12 5v14M5 12h14"/>,grid:<><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></>,list:<path d="M4 6h16M4 12h16M4 18h16"/>,close:<path d="m6 6 12 12M18 6 6 18"/>};
export function Icon({name}){return <svg className={styles.icon} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{paths[name]}</svg>}
export const workTarget=w=>w.kind==='personal'?{page:R.personalWork.id,workspaceId:w.id}:{page:R.teamWork.id,teamId:w.ownerTeamID,workspaceId:w.id};
export const libraryPages=[R.library.id,R.libraryResources.id,R.libraryKits.id,R.libraryPackages.id];
export function NavItem({label,icon,target,indent=false,disabled=false}){const route=useNavigation(),busy=useAppSelector(selectBusy);
const active=route.page===target.page&&(route.teamId??null)===(target.teamId??null)&&(route.workspaceId??null)===(target.workspaceId??null);
return <Button variant="ghost" className={styles.item} data-indent={indent||undefined} aria-current={active?'page':undefined} disabled={busy||disabled} onClick={()=>route.navigate(target.page,{teamId:target.teamId,workspaceId:target.workspaceId})}><Icon name={icon}/><span>{label}</span></Button>}
export function LibraryNavigation(){const c=useResources(r=>r.product);return <>{[[c.discover,'library',R.library],[c.resources,'file',R.libraryResources],[c.kits,'layers',R.libraryKits],[c.packages,'package',R.libraryPackages]].map(([label,icon,r])=><NavItem key={r.id} label={label} icon={icon} target={{page:r.id}}/>)}</>}
