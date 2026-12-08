import React,{useState} from 'react';
import TeamPage from '~/views/teams/TeamPage';
import { useResources } from '~/core/i18n/index.js';
import { PageFeedback } from '~/layouts/PageFrame';
import { Button } from '~/components/ui/Button';
import { Form } from '~/components/ui/Form';
import { InputField } from '~/components/ui/Input';
import { useFormValidation } from '~/hooks/useFormValidation.js';
import { workspaceNameIssue } from '~/core/validation/workspace.js';
import { routePrivate } from '~/config/routes.config.ts';

export default function TeamWorkspaces(){
  return <><PageFeedback/><TeamPage>{model=><WorkspaceList {...model}/>}</TeamPage></>;
}
function WorkspaceList({detail,teamId,navigate,busy,createWorkspace}){
  const copy=useResources($=>$.layout.SettingsLayout);
  const [name,setName]=useState('');
  const form=useFormValidation({name},{name:workspaceNameIssue});
  return <section className="stack"><h2>{copy.workspaces}</h2><p>{copy.team_workspaces_description}</p>
    {detail.workspaces.length===0?<p>{copy.empty_workspaces}</p>:detail.workspaces.map(w=><div key={w.id} className="surface-row"><Button variant="secondary" layout="multiline" disabled={busy} onClick={()=>navigate(routePrivate.teamWorkspaceDetail.id,{teamId,workspaceId:w.id})}>{w.name}</Button></div>)}
    {detail.role==='owner'&&<Form className="stack" noValidate onSubmit={e=>{e.preventDefault();if(!busy&&form.validate(e.currentTarget))void createWorkspace({name:name.trim()})}}>
      <InputField label={copy.workspace_name} required disabled={busy} {...form.field('name',e=>setName(e.target.value))}/>
      <Button type="submit" disabled={busy}>{copy.create_workspace}</Button>
    </Form>}
  </section>;
}
