import React from 'react';
import { Button } from '../../../components/ui/Button/index.js';
import { useResources } from '../../../core/i18n/index.js';
import { sceneDuration, useSceneController } from './useSceneController.js';
import styles from './ProductShowcase.module.css';

// One persistent application frame; only its contents change.
function ArtworkFrame({ labels, active, children }) {
  return <svg className={styles.artwork} viewBox="0 0 320 194" fill="none" aria-hidden="true">
    <rect className={styles.backplate} x="17" y="17" width="285" height="156" rx="12" transform="rotate(-3 160 95)"/>
    <rect className={styles.card} x="12" y="9" width="296" height="166" rx="10"/>
    <path className={styles.divider} d="M12 35h296M87 35v140"/>
    <circle className={styles.brandFill} cx="24" cy="22" r="3.5"/>
    <circle className={styles.dot} cx="35" cy="22" r="3"/>
    <text className={styles.headingText} x="45" y="25">Bescom</text>
    <path className={styles.divider} strokeLinecap="round" d="M275 22h7m4 0h7"/>
    <rect className={styles.navHighlight} x="17" y="44" width="65" height="22" rx="4"
      style={{transform: 'translateY(' + active * 25 + 'px)'}}/>
    {labels.map(({id,label,icon},index)=><g key={id} className={styles.navItem} data-selected={index===active}>
      <path className={styles.navIcon} d={icon} transform={'translate(0 '+index*25+')'}/>
      <text className={styles.navText} x="35" y={58+index*25}>{label}</text>
    </g>)}
    {children}
  </svg>;
}

// Decorative mock controls, never connected to an actual mutation.
function SceneAction({ children }) {
  return <g className={styles.action}>
    <rect className={styles.brandFill} x="249" y="43" width="48" height="16" rx="4"/>
    <text className={styles.onBrandText} x="273" y="53.5" textAnchor="middle">{children}</text>
  </g>;
}

function Cursor({ scene, x, y }) {
  return <g transform={'translate('+x+' '+y+')'}>
    <circle className={styles.clickRing} r="12"/>
    <g className={styles.cursor} data-scene={scene}>
      <path d="M0 0 3 13 6 9 10 11 12 8 8 6 12 4Z"/>
    </g>
  </g>;
}

function WorkspaceArtwork({ copy }) {
  return <>
    <text className={styles.headingText} x="97" y="53">{copy.panel}</text>
    <SceneAction>{copy.create}</SceneAction>
    <g className={styles.workspaceCard}>
      <rect className={styles.featureCard} x="97" y="64" width="200" height="42" rx="6"/>
      <rect className={styles.brandFill} x="105" y="72" width="26" height="26" rx="6"/>
      <text className={styles.onBrandText} x="118" y="89" textAnchor="middle">Aa</text>
      <text className={styles.headingText} x="139" y="80">{copy.workspaceName}</text>
      <text className={styles.detailText} x="139" y="92">{copy.personal}</text>
      <rect className={styles.paper} x="254" y="75" width="35" height="18" rx="9"/>
      <text className={styles.detailText} x="271.5" y="86" textAnchor="middle">EN</text>
    </g>
    <g className={styles.activity}>
      <text className={styles.detailText} x="97" y="118">{copy.focus}</text>
      {[
        {label:copy.reading,icon:'M3 3h8v10H3zM5 6h4m-4 3h4'},
        {label:copy.listening,icon:'M2 9V7a5 5 0 0 1 10 0v2M2 9h3v4H2zM9 9h3v4H9z'},
        {label:copy.writing,icon:'M3 11l1-4 6-6 3 3-6 6zM3 11l4-1'},
        {label:copy.speaking,icon:'M5 2a2 2 0 0 1 4 0v5a2 2 0 0 1-4 0zM3 7a4 4 0 0 0 8 0M7 11v3'}
      ].map(({label,icon},index)=><g key={label} transform={'translate('+(97+(index%2)*102)+' '+(124+Math.floor(index/2)*21)+')'}>
        <rect className={styles.tile} width="98" height="19" rx="4"/>
        <path className={styles.skillIcon} d={icon} transform="translate(4 3) scale(.85)"/>
        <text className={styles.headingText} x="22" y="12.5">{label}</text>
      </g>)}
    </g>
    <Cursor scene="workspace" x={275} y={51}/>
  </>;
}

function LearningArtwork({ copy }) {
  return <>
    <text className={styles.headingText} x="97" y="53">{copy.panel}</text>
    <text className={styles.detailText} x="297" y="53" textAnchor="end">EN · B1</text>
    <g className={styles.readingCard}>
      <rect className={styles.tile} x="97" y="64" width="200" height="54" rx="6"/>
      <text className={styles.headingText} x="105" y="77">Small habits, big changes</text>
      <rect className={styles.soft} x="105" y="83" width="42" height="11" rx="2"/>
      <text className={styles.wordText} x="108" y="91">Consistent</text>
      <text className={styles.detailText} x="151" y="91">practice builds confidence.</text>
      <path className={styles.divider} strokeLinecap="round" d="M105 101h171m-171 7h142"/>
    </g>
    <g className={styles.vocabularyCard}>
      <rect className={styles.featureCard} x="97" y="124" width="200" height="43" rx="6"/>
      <text className={styles.detailText} x="105" y="135">{copy.wordbook}</text>
      <text className={styles.wordText} x="105" y="148">consistent</text>
      <text className={styles.detailText} x="105" y="159">/kənˈsɪstənt/ · adjective</text>
      <rect className={styles.brandFill} x="249" y="135" width="39" height="20" rx="5"/>
      <path className={styles.onBrandStroke} d="M255 145l2 2 4-5" strokeLinecap="round" strokeLinejoin="round"/>
      <text className={styles.onBrandText} x="273" y="147.5" textAnchor="middle">{copy.saved}</text>
    </g>
    <Cursor scene="learning" x={127} y={89}/>
  </>;
}

function CollaborationArtwork({ copy }) {
  return <>
    <text className={styles.headingText} x="97" y="53">{copy.panel}</text>
    <SceneAction>{copy.invite}</SceneAction>
    <g className={styles.workspaceCard}>
      <rect className={styles.featureCard} x="97" y="64" width="200" height="33" rx="6"/>
      <text className={styles.headingText} x="105" y="77">{copy.group}</text>
      <text className={styles.detailText} x="105" y="89">{copy.shared}</text>
      {['M','L','A'].map((initial,index)=><g key={initial}>
        <circle className={index===0?styles.brandFill:styles.paper} cx={260+index*13} cy="80" r="8" stroke="var(--surface)"/>
        <text className={index===0?styles.onBrandText:styles.headingText} x={260+index*13} y="82.5" textAnchor="middle">{initial}</text>
      </g>)}
    </g>
    <g className={styles.memberRow}>
      <rect className={styles.tile} x="97" y="104" width="200" height="26" rx="5"/>
      <circle className={styles.soft} cx="110" cy="117" r="8"/>
      <text className={styles.headingText} x="110" y="119.5" textAnchor="middle">M</text>
      <text className={styles.detailText} x="124" y="113">Minh · {copy.partner}</text>
      <text className={styles.headingText} x="124" y="123">Let's practice together!</text>
    </g>
    <g className={styles.invitedRow}>
      <rect className={styles.tile} x="97" y="136" width="200" height="26" rx="5"/>
      <path className={styles.skillIcon} d="M105 142h12v14h-12zM108 146h6m-6 3h6"/>
      <text className={styles.headingText} x="124" y="147">{copy.material}</text>
      <text className={styles.detailText} x="124" y="156">{copy.share}</text>
    </g>
    <Cursor scene="collaboration" x={275} y={51}/>
  </>;
}

// One catalog owns scene order, artwork, icon and matching locale key.
const scenes = Object.freeze([
  { id: 'workspace', Artwork: WorkspaceArtwork, icon:'M23 51h7v7h-7zM24 53h5' },
  { id: 'learning', Artwork: LearningArtwork, icon:'M23 51h7v8h-7zM25 53h3m-3 3h3' },
  { id: 'collaboration', Artwork: CollaborationArtwork, icon:'M25 52a2 2 0 1 0 4 0 2 2 0 0 0-4 0m-2 7v-1a4 4 0 0 1 8 0v1' },
]);

export default function ProductShowcase({ blocked }) {
  const copy = useResources($ => $.layout.ProductShowcase);
  const { active, revision, rotation, autoplay, motion, region, progress, select, inspect, toggleRotation } =
    useSceneController(scenes.length, blocked);
  const { id } = scenes[active];
  const labels = scenes.map(({id,icon}) => ({id,icon,label:copy[id].navigation}));
  return <section ref={region} aria-label={copy.label} className={styles.showcase}
    data-motion={motion} style={{'--scene-duration': sceneDuration+'ms'}}>
    {rotation && <Button type="button" size="sm" variant="link" className={styles.rotationControl}
      disabled={blocked} onClick={toggleRotation}>{autoplay ? copy.stopRotation : copy.startRotation}</Button>}
    <div className={styles.stage}>
      <ArtworkFrame labels={labels} active={active}>
        {scenes.map(({id:sceneId, Artwork})=><g key={sceneId} className={styles.scene} data-active={sceneId===id}>
          <g key={sceneId===id?revision:'inactive'}>
            <Artwork copy={copy[sceneId]}/>
          </g>
        </g>)}
      </ArtworkFrame>
      <div className={styles.copyStack} aria-live={autoplay?'off':'polite'}
        tabIndex={autoplay?0:undefined} aria-label={copy.inspect}
        onPointerEnter={event=>{if(event.pointerType==='mouse')inspect(true)}}
        onPointerLeave={event=>{if(!event.currentTarget.contains(document.activeElement))inspect(false)}}
        onPointerCancel={event=>{if(!event.currentTarget.contains(document.activeElement))inspect(false)}}
        onFocus={()=>inspect(true)}
        onBlur={event=>{if(!event.currentTarget.matches(':hover'))inspect(false)}}>
        {scenes.map(scene=><div key={scene.id} className={styles.sceneCopy} data-active={scene.id===id} aria-hidden={scene.id!==id}>
          <h3>{copy[scene.id].title}</h3>
          <p>{copy[scene.id].description}</p>
        </div>)}
      </div>
    </div>
    <small className={styles.preview}>{copy.preview}</small>
    <div className={styles.controls}>
      {scenes.map((scene,index)=><Button key={scene.id} type="button" disabled={blocked} size="icon" variant="ghost" className={styles.indicator}
        aria-label={copy[scene.id].title} aria-current={active===index?'true':undefined} onClick={()=>{inspect(false);select(index)}}>
        <span className={styles.track} aria-hidden="true">
          {active===index&&<span ref={progress} className={styles.progress}/>}
        </span>
      </Button>)}
    </div>
  </section>;
}
