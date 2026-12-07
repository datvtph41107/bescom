import { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Button } from '../../src/components/ui/Button/Button.tsx';
import '../../src/styles/index.css';
import styles from './WorkspacePreview.module.css';

const workspaces = {
    personal: { name: 'My English', scope: 'Personal', description: 'Continue where you left off' },
    partner: { name: 'Study Partner', scope: 'Shared', description: 'Practice conversation together' },
    classroom: { name: 'English Class', scope: 'Shared', description: 'Writing assignment' },
} as const;
type Workspace = keyof typeof workspaces;
type View = 'continue' | 'resources' | 'writing' | 'people' | 'share';
const views = ['continue', 'resources', 'writing', 'people'] as const;
type Context = { workspace: Workspace; view: View };
function readContext(): Context {
    const [workspace, view] = window.location.hash.slice(1).split('/');
    return {
        workspace: workspace && Object.hasOwn(workspaces, workspace) ? workspace as Workspace : 'personal',
        view: [...views, 'share'].includes(view) ? view as View : 'continue',
    };
}

function WorkspacePreview() {
    const [context, setContext] = useState(readContext);
    const [note, setNote] = useState('Attention is different from time spent studying.');
    const [granted, setGranted] = useState(false);
    const [drafts, setDrafts] = useState<Record<Workspace, string>>({
        personal: 'Consistent practice helps me improve my English.',
        partner: '',
        classroom: 'Consistent practice helps me improve my English.',
    });
    const [submitted, setSubmitted] = useState<string | null>(null);
    const [teacherPreview, setTeacherPreview] = useState(false);
    const [notice, setNotice] = useState('');
    useEffect(() => {
        const change = () => { setContext(readContext()); setNotice(''); setTeacherPreview(false); };
        window.addEventListener('hashchange', change);
        return () => window.removeEventListener('hashchange', change);
    }, []);
    const { workspace, view } = context;
    const current = workspaces[workspace];
    const navigate = (target: Workspace, destination: View) => {
        window.location.hash = target + '/' + destination;
    };
    const hasResource = workspace === 'personal' || (workspace === 'partner' && granted);
    const showShare = workspace === 'personal' && view === 'share';
    const writeDraft = (value: string) => setDrafts(previous => ({ ...previous, [workspace]: value }));
    const submit = () => {
        if (workspace !== 'classroom' || !drafts.classroom.trim()) return;
        setSubmitted(drafts.classroom);
        setNotice('Submitted version captured. Later draft edits remain private.');
    };
    return <div className={styles.shell}>
        <aside className={styles.sidebar}>
            <h1>bescom</h1>
            <p className={styles.eyebrow}>Research preview</p>
            <nav aria-label="Workspaces">
                <p className={styles.eyebrow}>Your workspaces</p>
                {(Object.keys(workspaces) as Workspace[]).map(id => <a key={id} aria-current={workspace === id ? 'page' : undefined} href={'#' + id + '/continue'}>{workspaces[id].name}<small>{workspaces[id].scope}</small></a>)}
            </nav>
            <nav aria-label="Workspace pages">
                <p className={styles.eyebrow}>Workspace</p>
                {views.filter(v => v !== 'people' || workspace !== 'personal').map(v => <a key={v} aria-current={view === v ? 'page' : undefined} href={'#' + workspace + '/' + v}>{v[0].toUpperCase() + v.slice(1)}</a>)}
            </nav>
            <p className={styles.muted}>Synthetic data · no account or API</p>
        </aside>
        <main className={styles.main}>
            <header className={styles.header}><div><p className={styles.eyebrow}>{current.scope} / {view}</p><h2>{showShare ? 'Share resource' : current.name}</h2><p className={styles.muted}>{current.description}</p></div><span className={styles.scope}>Dev only</span></header>
            <p className={styles.preview}>Local interaction study. Refresh resets all changes. Do not enter private data.</p>
            {notice && <p role="status" className={styles.notice}>{notice}</p>}
            {view === 'continue' && <section className={styles.stack}>
                <h3>Continue learning</h3>
                {hasResource && <div className={styles.panel}><h4>The psychology of attention</h4><p>{workspace === 'personal' ? 'Article · Private note' : 'Shared reference · View only'}</p><Button onClick={() => navigate(workspace, 'resources')}>Open resource</Button></div>}
                {workspace === 'partner' && !granted && <div className={styles.panel}><h4>No shared resource yet</h4><p>Share a reference from My English to begin.</p></div>}
                <div className={styles.panel}><h4>{workspace === 'classroom' ? 'Describe a daily habit' : 'My writing'}</h4><p>Draft · Only you</p><Button variant="outline" onClick={() => navigate(workspace, 'writing')}>Continue writing</Button></div>
            </section>}
            {view === 'resources' && <section className={styles.stack}>
                {hasResource ? <>
                    <article className={styles.panel}><h3>The psychology of attention</h3><p className={styles.muted}>Illustrative article · English</p><p>Attention is limited. The way we organize our environment can influence how we learn and work.</p><p>Consistent practice helps us develop our abilities over time.</p>{workspace === 'personal' && <Button variant="outline" onClick={() => navigate('personal', 'share')}>Share resource</Button>}</article>
                    {workspace === 'personal' && <div className={styles.panel}><label htmlFor="private-note"><strong>My note · Only you</strong></label><textarea id="private-note" rows={4} value={note} onChange={e => setNote(e.target.value)} /><p className={styles.muted}>Kept in this preview only; not included in sharing.</p></div>}
                    {workspace === 'partner' && <p className={styles.muted}>View access to reference only. Personal notes and history are excluded.</p>}
                </> : <div className={styles.panel}><h3>No accessible resource</h3><p>Nothing is shared here, or access has been revoked.</p></div>}
            </section>}
            {showShare && <section className={styles.stack}>
                <div className={styles.panel}><h3>The psychology of attention</h3><dl><dt>Destination</dt><dd>Study Partner</dd><dt>Permission</dt><dd>View resource reference</dd><dt>Not included</dt><dd>Private notes, drafts, history or membership</dd></dl>
                    <div className={styles.actions}><Button disabled={granted} onClick={() => { setGranted(true); setNotice('Reference shared in this preview. Membership unchanged.'); }}>Share reference</Button><Button variant="outline" onClick={() => navigate('personal', 'resources')}>Back</Button></div>
                </div><div className={styles.panel}><h3>Resource access</h3><p>{granted ? 'Study Partner · View only' : 'Only you · No shared grant'}</p>{granted && <div className={styles.actions}><Button variant="outline" onClick={() => { setGranted(false); setNotice('Reference access revoked in this preview.'); }}>Revoke access</Button><Button variant="outline" onClick={() => navigate('partner', 'resources')}>Open destination</Button></div>}</div>
            </section>}
            {view === 'share' && !showShare && <p role="alert">This context cannot share that resource.</p>}
            {view === 'writing' && <section className={styles.stack}>
                {workspace === 'classroom' && <div className={styles.panel}><h3>Describe a daily habit</h3><p>Teacher can review the submitted version only.</p><Button variant="outline" onClick={() => setTeacherPreview(v => !v)}>{teacherPreview ? 'Return to learner preview' : 'Preview teacher access'}</Button></div>}
                {workspace === 'classroom' && teacherPreview ? <div className={styles.panel}><h3>Teacher preview</h3><p>{submitted ?? 'No submission yet. Private draft unavailable.'}</p></div> : <div className={styles.panel}><label htmlFor="draft"><strong>Private draft · Only you</strong></label><textarea id="draft" rows={8} value={drafts[workspace]} onChange={e => writeDraft(e.target.value)} /><p className={styles.muted}>Local state only. Edits are not sent to a server.</p>{workspace === 'classroom' && <Button disabled={!drafts.classroom.trim()} onClick={submit}>Submit for review</Button>}</div>}
                {workspace === 'classroom' && !teacherPreview && submitted !== null && <div className={styles.panel}><h3>Submitted version</h3><p>{submitted}</p><p className={styles.muted}>Editing the private draft does not change this version.</p></div>}
            </section>}
            {view === 'people' && <section className={styles.panel}><h3>{workspace === 'personal' ? 'Personal workspace' : 'People'}</h3><p>{workspace === 'partner' ? 'You · Study partner' : workspace === 'classroom' ? 'You · Teacher' : 'Only you'}</p><p className={styles.muted}>Illustrative membership. Sharing a resource does not add people.</p></section>}
        </main>
    </div>;
}

const root = document.getElementById('root');
if (import.meta.env.DEV && root) createRoot(root).render(<WorkspacePreview />);
