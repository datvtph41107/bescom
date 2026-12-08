import React from 'react';
import { useResources } from '~/core/i18n/index.js';
import { useNavigation } from '~/routes/navigation.context.ts';
import { routePrivate as R } from '~/config/routes.config.ts';
import { Button } from '~/components/ui/Button';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import { useAppSelector } from '~/redux/hooks.ts';
import { selectBusy } from '~/redux/slices/operation.slice.ts';
import s from '~/views/workspaces/ProductViews.module.css';
import styles from './Library.module.css';
import PersonalResources from './PersonalResources.jsx';

function CategoryArtwork({kind,label}){
    return <div className={styles.cover} data-kind={kind} aria-hidden="true"><div className={styles.paperBack}/><div className={styles.paper}><small>DISCOVER · BUILD · CONNECT</small><Icon name={kind}/><span>{label}<b>.</b></span><i/><i/></div></div>
}
export default function Library(){
    const c=useResources(r=>r.product),reader=useResources(r=>r.reader),route=useNavigation(),busy=useAppSelector(selectBusy);
    const categories=[[R.libraryResources,c.resources,c.resourceDescription,'file'],[R.libraryKits,c.kits,c.kitDescription,'layers'],[R.libraryPackages,c.packages,c.packageDescription,'package']];
    const current=categories.find(([r])=>r.id===route.page);
    const tabs=[[R.library,c.discover],...categories];
    return <div className={s.page+' '+styles.library}>
      <header className={s.heading}><div><h1>{c.library}</h1><p>{c.libraryDescription}</p></div></header>
      <nav className={styles.tabs} aria-label={c.library}>{tabs.map(([r,label])=><Button key={r.id} variant="ghost" disabled={busy} aria-current={r.id===route.page?'page':undefined} onClick={()=>route.navigate(r.id)}>{label}</Button>)}</nav>
      {!current?<><section className={styles.feature}><div><span>{c.brandStory}</span><h2>{c.discoveryHeading}</h2><p>{c.libraryDescription}</p></div><div className={styles.featureArt} aria-hidden="true"><div><small>WORD OF THE MOMENT</small><strong>Curiosity<b>.</b></strong><p>{c.curiosityDefinition}</p></div></div></section><section className={s.section}><h2>{c.discover}</h2><div className={styles.grid}>{categories.map(([r,label,desc,icon])=><button type="button" key={r.id} disabled={busy} onClick={()=>route.navigate(r.id)} className={styles.category}><CategoryArtwork kind={icon} label={label}/><span className={styles.categoryTitle}>{label}<Icon name="arrow"/></span><small>{desc}</small></button>)}</div></section></>:route.page===R.libraryResources.id?<PersonalResources/>:route.page===R.libraryKits.id?<section className={styles.kitDetail}><div className={styles.kitIcon}><Icon name="file"/></div><div><h2>{reader.readerKit}</h2><p>{reader.readerKitDescription}</p><small>{reader.readerAvailable}</small><div><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.personalHome.id)}>{reader.openReader}<Icon name="arrow"/></Button></div></div></section>:<><section className={styles.categoryHeader}><div><h2>{current[1]}</h2><p>{current[2]}</p></div><CategoryArtwork kind={current[3]} label={current[1]}/></section><section className={styles.unavailable} role="status"><span className={styles.unavailableIcon}><Icon name={current[3]}/></span><h3>{c.notAvailable}</h3><p>{reader.packageCandidate}</p><Button variant="outline" disabled={busy} onClick={()=>route.navigate(R.library.id)}>{c.browseLibrary}</Button></section></>}
      {!current&&<p className={styles.notice}><Icon name="library"/>{reader.readerAvailable} · {reader.packageCandidate}</p>}
    </div>;
}
