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

function Notice({ children, label, location = false }) {
  return <g className={styles.notice}>
    <rect className={styles.card} x="166" y="147" width="145" height="36" rx="7"/>
    {location?<circle className={styles.brandFill} cx="178" cy="165" r="5"/>:<>
      <circle className={styles.success} cx="178" cy="165" r="7"/>
      <path className={styles.successMark} d="m175 165 2 2 4-5"/>
    </>}
    <text className={styles.noticeText} x="190" y="162">{children}</text>
    <text className={styles.detailText} x="190" y="173">{label}</text>
  </g>;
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

function WorkspaceArtwork({ copy, roles }) {
  return <>
    <text className={styles.headingText} x="97" y="53">{copy.panel}</text>
    <SceneAction>{copy.create}</SceneAction>
    <g className={styles.workspaceCard}>
      <rect className={styles.soft} x="97" y="68" width="96" height="39" rx="5"/>
      <rect className={styles.brandFill} x="104" y="75" width="13" height="13" rx="3"/>
      <path className={styles.onBrandStroke} d="M107 79h7v5h-7z"/>
      <text className={styles.detailText} x="122" y="81">{copy.personal}</text>
      <text className={styles.headingText} x="104" y="99">{copy.workspaceName}</text>
    </g>
    <g className={styles.accessCard}>
      <rect className={styles.tile} x="199" y="68" width="98" height="39" rx="5"/>
      <text className={styles.detailText} x="207" y="81">{copy.access}</text>
      <text className={styles.headingText} x="207" y="98">{roles.owner}</text>
    </g>
    <g className={styles.activity}>
      <path className={styles.divider} d="M97 123h200M97 140h200M97 157h200"/>
      <path className={styles.soft} d="M99 154l25-13 30 6 26-18 33 9 35-14 46-9v39Z"/>
      <path className={styles.chart} pathLength="1" d="M99 154l25-13 30 6 26-18 33 9 35-14 46-9"/>
    </g>
    <Notice label={copy.noticeDetail}>{copy.notice}</Notice>
    <Cursor scene="workspace" x={275} y={51}/>
  </>;
}

function LearningArtwork({ copy }) {
  return <>
    <text className={styles.headingText} x="97" y="53">{copy.panel}</text>
    <rect className={styles.tile} x="97" y="64" width="200" height="86" rx="5"/>
    <text className={styles.headingText} x="108" y="82">{copy.reading}</text>
    <path className={styles.divider} d="M108 92h168m-168 12h145m-145 12h160"/>
    <text className={styles.detailText} x="108" y="136">{copy.note}</text>
    <Notice label={copy.noticeDetail}>{copy.notice}</Notice>
    <Cursor scene="learning" x={132} y={81}/>
  </>;
}

function CollaborationArtwork({ copy, roles, membersLabel }) {
  const rows = [
    { name: 'Alex', role: roles.owner, initial: 'A' },
    { name: 'Minh', role: roles.editor, initial: 'M' },
    { name: 'Linh', role: copy.pending, initial: 'L' },
  ];
  return <>
    <text className={styles.headingText} x="97" y="53">{membersLabel}</text>
    <SceneAction>{copy.invite}</SceneAction>
    {rows.map(({name,role,initial},index)=><g key={name} className={index===2?styles.invitedRow:styles.memberRow}>
      {index===2&&<rect className={styles.soft} x="97" y="115" width="200" height="25" rx="4"/>}
      <circle className={styles.soft} cx="110" cy={74+index*27} r="8"/>
      <text className={styles.headingText} x="110" y={77+index*27} textAnchor="middle">{initial}</text>
      <text className={styles.headingText} x="124" y={77+index*27}>{name}</text>
      <text className={styles.detailText} x="292" y={77+index*27} textAnchor="end">{role}</text>
      {index<2&&<path className={styles.divider} d={'M97 '+(88+index*27)+'h200'}/>}
    </g>)}
    <Notice label={copy.noticeDetail}>{copy.notice}</Notice>
    <Cursor scene="collaboration" x={275} y={51}/>
  </>;
}

// One catalog owns scene order, artwork, icon and matching locale key.
const scenes = Object.freeze([
  { id: 'workspace', Artwork: WorkspaceArtwork, icon:'M23 51h7v7h-7zM24 53h5' },
  { id: 'learning', Artwork: LearningArtwork, icon:'M23 51h7v7h-7zM23 55h7m-4-4v7' },
  { id: 'collaboration', Artwork: CollaborationArtwork, icon:'M25 52a2 2 0 1 0 4 0 2 2 0 0 0-4 0m-2 7v-1a4 4 0 0 1 8 0v1' },
]);

export default function ProductShowcase({ blocked }) {
  const copy = useResources($ => $.layout.ProductShowcase);
  const roles = useResources($ => $.roles);
  const membersText = useResources($ => $.teams.TeamMembers);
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
            <Artwork copy={copy[sceneId]} roles={roles} membersLabel={membersText.members}/>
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
