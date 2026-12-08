import React from 'react';
import { Button } from '../../../components/ui/Button/index.js';
import { useResources } from '../../../core/i18n/index.js';
import { sceneDuration, useSceneController } from './useSceneController.js';
import styles from './ProductShowcase.module.css';

// Illustrative English learning objects, not live feature controls or data.
function DiscoverArtwork() {
  return <>
    <text className={styles.eyebrow} x="16" y="22">01 / DISCOVER</text>
    <g className={styles.early}>
      <g transform="rotate(-8 83 72)">
        <rect className={styles.paper} x="27" y="43" width="100" height="60" rx="7"/>
        <text className={styles.fadedSerif} x="77" y="80" textAnchor="middle" fontSize="27">Hello.</text>
      </g>
      <g transform="rotate(7 265 65)">
        <rect className={styles.paper} x="224" y="43" width="92" height="45" rx="7"/>
        <path className={styles.wave} d="M238 65v-5 M244 65v8 M250 65V53 M256 65v14 M262 65V49 M268 65v12 M274 65V55 M280 65v7 M286 65V59 M292 65v4 M298 65V58"/>
      </g>
    </g>
    <g className={styles.hero}>
      <rect className={styles.shadow} x="21" y="83" width="298" height="125" rx="12"/>
      <rect className={styles.paper} x="21" y="78" width="298" height="125" rx="12"/>
      <text className={styles.micro} x="39" y="101">WORD OF THE MOMENT</text>
      <text className={styles.serif} x="38" y="141" fontSize="37">Curiosity<tspan className={styles.accent}>.</tspan></text>
      <g className={styles.late}>
        <text className={styles.muted} x="40" y="162" fontSize="12">/ˌkjʊəriˈɒsəti/</text>
        <text className={styles.muted} x="40" y="184" fontSize="10.5">A strong desire to learn or know something.</text>
        <circle className={styles.warm} cx="283" cy="127" r="17"/>
        <path className={styles.accentStroke} d="M274 125h4l5-5v14l-5-5h-4z M287 122q6 5 0 10 M290 119q9 8 0 16"/>
      </g>
    </g>
    <text className={styles.footerLabel} x="170" y="229" textAnchor="middle">READ · LISTEN · EXPLORE</text>
  </>;
}

function BuildArtwork() {
  return <>
    <text className={styles.eyebrow} x="16" y="22">02 / BUILD</text>
    <g className={styles.early}>
      <g transform="rotate(-9 91 101)">
        <rect className={styles.shadow} x="25" y="48" width="138" height="139" rx="8"/>
        <rect className={styles.paper} x="25" y="43" width="138" height="139" rx="8"/>
        <text className={styles.micro} x="38" y="62">READING</text>
        <text className={styles.serif} x="38" y="82" fontSize="15" fontWeight="700">Small habits,</text>
        <text className={styles.serif} x="38" y="99" fontSize="15" fontWeight="700">big changes.</text>
        <g className={styles.highlight}>
          <rect className={styles.warm} x="37" y="110" width="65" height="12" rx="2"/>
          <text className={styles.ink} x="41" y="119" fontSize="9">Consistency</text>
        </g>
        <path className={styles.rule} d="M38 131h107m-107 10h90m-90 10h100m-100 10h70"/>
      </g>
    </g>
    <g className={styles.links}>
      <path className={styles.link} d="M145 119 Q178 84 202 99 M155 132 Q186 166 222 168"/>
    </g>
    <g className={styles.middle}>
      <g transform="rotate(5 247 85)">
        <rect className={styles.shadow} x="176" y="47" width="145" height="82" rx="8"/>
        <rect className={styles.paper} x="176" y="42" width="145" height="82" rx="8"/>
        <text className={styles.micro} x="189" y="60">VOCABULARY</text>
        <text className={styles.serif} x="189" y="83" fontSize="17" fontWeight="700">Consistency</text>
        <text className={styles.muted} x="189" y="102" fontSize="10">Regular, repeated effort.</text>
      </g>
    </g>
    <g className={styles.late}>
      <g transform="rotate(-3 234 173)">
        <rect className={styles.shadow} x="153" y="144" width="160" height="73" rx="8"/>
        <rect className={styles.warmPaper} x="153" y="139" width="160" height="73" rx="8"/>
        <text className={styles.micro} x="166" y="157">MY NOTES</text>
        <text className={styles.serif} x="166" y="177" fontSize="14" fontStyle="italic">A little progress</text>
        <text className={styles.serif} x="166" y="194" fontSize="14" fontStyle="italic">every day.</text>
        <path className={styles.accent} d="M286 154l10-10 4 4-10 10-6 2z"/>
      </g>
    </g>
    <text className={styles.footerLabel} x="170" y="235" textAnchor="middle">CAPTURE · ORGANIZE · REVISIT</text>
  </>;
}

function ConnectArtwork() {
  return <>
    <text className={styles.eyebrow} x="16" y="22">03 / CONNECT</text>
    <g className={styles.early}>
      <circle className={styles.orbit} cx="170" cy="125" r="91" strokeDasharray="3 7"/>
      <circle className={styles.orbit} cx="170" cy="125" r="67"/>
      <circle className={styles.avatarWarm} cx="59" cy="78" r="20"/>
      <text className={styles.ink} x="59" y="84" textAnchor="middle" fontSize="17" fontWeight="600">M</text>
      <circle className={styles.avatarCool} cx="282" cy="82" r="20"/>
      <text className={styles.ink} x="282" y="88" textAnchor="middle" fontSize="17" fontWeight="600">L</text>
      <circle className={styles.avatarNeutral} cx="283" cy="185" r="20"/>
      <text className={styles.ink} x="283" y="191" textAnchor="middle" fontSize="17" fontWeight="600">A</text>
    </g>
    <g className={styles.links}>
      <path className={styles.link} d="M59 78Q124 60 170 125T283 185 M282 82Q218 68 170 125T59 185"/>
    </g>
    <g className={styles.middle}>
      <rect className={styles.shadow} x="89" y="96" width="162" height="72" rx="10"/>
      <rect className={styles.paper} x="89" y="91" width="162" height="72" rx="10"/>
      <text className={styles.micro} x="170" y="112" textAnchor="middle">SHARED WORKSPACE</text>
      <text className={styles.serif} x="170" y="136" textAnchor="middle" fontSize="19">English together.</text>
      <text className={styles.muted} x="170" y="151" textAnchor="middle" fontSize="9">Shared ideas. Individual growth.</text>
    </g>
    <g className={styles.late}>
      <rect className={styles.paper} x="16" y="164" width="139" height="37" rx="10"/>
      <path className={styles.paper} d="M42 200l-8 8v-8" strokeLinejoin="round"/>
      <text className={styles.ink} x="85" y="186" textAnchor="middle" fontSize="11">Let's practice today!</text>
      <rect className={styles.warmPaper} x="178" y="34" width="136" height="28" rx="9"/>
      <text className={styles.ink} x="246" y="52" textAnchor="middle" fontSize="10.5" fontWeight="600">What did you learn?</text>
    </g>
    <text className={styles.footerLabel} x="170" y="235" textAnchor="middle">SHARE · PRACTICE · GROW</text>
  </>;
}

const scenes = Object.freeze([
  { id: 'discover', Artwork: DiscoverArtwork },
  { id: 'build', Artwork: BuildArtwork },
  { id: 'connect', Artwork: ConnectArtwork },
]);

export default function ProductShowcase({ blocked }) {
  const copy = useResources($ => $.layout.ProductShowcase);
  const { active, revision, rotation, autoplay, motion, region, progress, select, inspect, toggleRotation } =
    useSceneController(scenes.length, blocked);

  return (
    <section ref={region} aria-label={copy.label} className={styles.showcase}
      data-motion={motion} style={{ '--scene-duration': sceneDuration + 'ms' }}>
      <div className={styles.stage}
        aria-live={autoplay ? 'off' : 'polite'}
        tabIndex={autoplay ? 0 : undefined} aria-label={copy.inspect}
        onPointerEnter={event => { if (event.pointerType === 'mouse') inspect(true); }}
        onPointerLeave={event => { if (!event.currentTarget.contains(document.activeElement)) inspect(false); }}
        onPointerCancel={event => { if (!event.currentTarget.contains(document.activeElement)) inspect(false); }}
        onFocus={() => inspect(true)}
        onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget) && !event.currentTarget.matches(':hover')) inspect(false); }}>
        {scenes.map(({ id, Artwork }, index) => (
          <div key={id} className={styles.scene} data-active={index === active} aria-hidden={index !== active}>
            <svg className={styles.artwork} viewBox="0 0 340 245" fill="none" aria-hidden="true">
              <g key={index === active ? revision : 'inactive'}><Artwork /></g>
            </svg>
            <div className={styles.sceneCopy}>
              <h3>{copy[id].title}</h3>
              <p>{copy[id].description}</p>
            </div>
          </div>
        ))}
      </div>
      <div className={styles.controls}>
        {scenes.map(({ id }, index) => (
          <Button key={id} type="button" disabled={blocked} size="icon" variant="ghost" className={styles.indicator}
            aria-label={copy[id].title} aria-current={active === index ? 'true' : undefined}
            onClick={() => { inspect(false); select(index); }}>
            <span className={styles.track} aria-hidden="true">
              {active === index && <span ref={progress} className={styles.progress} />}
            </span>
          </Button>
        ))}
        {rotation && (
          <Button type="button" size="icon" variant="ghost" className={styles.rotationControl}
            aria-label={autoplay ? copy.stopRotation : copy.startRotation}
            disabled={blocked} onClick={toggleRotation}>
            <svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor" aria-hidden="true">
              {autoplay ? <path d="M4 3h3v10H4zM9 3h3v10H9z"/> : <path d="M5 3l8 5-8 5z"/>}
            </svg>
          </Button>
        )}
      </div>
      <small className={styles.preview}>{copy.preview}</small>
    </section>
  );
}
