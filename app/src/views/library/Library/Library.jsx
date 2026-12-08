import React from 'react';
import { useResources } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { Button } from '~/components/ui/Button';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import s from '~/views/workspaces/ProductViews.module.css';
export default function Library(){const c=useResources(r=>r.product),route=useNavigation();const tabs=[[R.library,c.discover,'library'],[R.libraryResources,c.resources,'file'],[R.libraryKits,c.kits,'layers'],[R.libraryPackages,c.packages,'package']];const current=tabs.find(([r])=>r.id===route.page)||tabs[0];return <div className={s.page}><div className={s.heading}><div><h1>{c.library}</h1><p>{c.libraryDescription}</p></div></div><nav className={s.tabs} aria-label={c.library}>{tabs.map(([r,label,icon])=><Button key={r.id} variant="ghost" aria-current={r.id===route.page?'page':undefined} onClick={()=>route.navigate(r.id)}><Icon name={icon}/>{label}</Button>)}</nav><div className={s.empty}><Icon name={current[2]}/><h2>{current[1]}</h2><p>{c.notAvailable}</p><p>{c.notAvailableDescription}</p></div></div>}
