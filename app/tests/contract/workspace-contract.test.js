import test from 'node:test';
import assert from 'node:assert/strict';
import { ApiError, isSessionInvalid, requestErrorCode } from '../../src/core/http/error.ts';
import { decodeWorkspace, decodeWorkspaceList, decodeWorkspaceSettings } from '../../src/schemas/workspace.schema.ts';
import { teamMembersSchema } from '../../src/schemas/team.schema.ts';

const personal = { id:'1',name:'Private',kind:'personal',tagline:'',logoColor:'pink',ownerUserID:'2',ownerTeamID:null };
const team = {id:'7',name:'Group',tagline:'',logoColor:'blue',ownerID:'2',role:'member'};
const shared = {...personal,id:'8',kind:'team',ownerUserID:null,ownerTeamID:'7'};
const expiresAt='2026-12-09T00:00:00Z';
test('personal workspace belongs only to its user',()=>{
    const detail={workspace:personal,role:'owner'};
    assert.deepEqual(decodeWorkspace(detail),detail);
    assert.throws(()=>decodeWorkspace({...detail,role:'member'}),/unexpected_response/);
    assert.throws(()=>decodeWorkspace({...detail,workspace:{...personal,ownerTeamID:'7'}}),/unexpected_response/);
});
test('team workspace requires distinct team identity and session grant',()=>{
    const detail={workspace:shared,role:'member',teamAccessExpiresAt:expiresAt};
    assert.deepEqual(decodeWorkspace(detail,'8'),detail);
    assert.throws(()=>decodeWorkspace(detail,'7'),/unexpected_response/);
    assert.throws(()=>decodeWorkspace({...detail,teamAccessExpiresAt:undefined}),/unexpected_response/);
});
test('account catalog distinguishes team IDs, workspace IDs, team invitations',()=>{
    const {ownerUserID,...summary}=personal;
    const list={workspaces:[{...summary,role:'owner'}],teams:[team],invitations:[{id:'4',teamID:'7',name:'Group',role:'member',expiresAt}]};
    assert.deepEqual(decodeWorkspaceList(list),list);
    assert.throws(()=>decodeWorkspaceList({...list,invitations:[{id:'4',workspaceID:'8',name:'Group',role:'member',expiresAt}]}),/unexpected_response/);
});
test('team members have collective roles, not workspace roles',()=>{
    const owner={userID:'2',username:'',displayName:'Owner',role:'owner'};
    const member={userID:'3',username:'',displayName:'Member',role:'member'};
    assert.equal(teamMembersSchema.safeParse({members:[owner,member],invitations:[]}).success,true);
    assert.equal(teamMembersSchema.safeParse({members:[owner,{...member,role:'editor'}],invitations:[]}).success,false);
});

test('settings metadata may be read without a working grant; working detail still requires it',()=>{
  const settings={workspace:shared,role:'member'};
  assert.deepEqual(decodeWorkspaceSettings(settings,'8'),settings);
  assert.throws(()=>decodeWorkspaceSettings(settings,'7'),/unexpected_response/);
  assert.throws(()=>decodeWorkspace(settings,'8'),/unexpected_response/);
});

test('workspace settings errors require a machine-readable status for session and feedback', () => {
  for (const [httpStatus, code] of [
    [400, 'invalid_workspace'], [401, 'invalid_session'], [403, 'invalid_request_origin'],
    [404, 'workspace_not_found'], [500, 'internal_error'],
  ]) {
    const error = new ApiError(httpStatus, { status: code });
    assert.equal(requestErrorCode(error), code);
    assert.equal(isSessionInvalid(error), httpStatus === 401);
  }
  const messageOnly = new ApiError(401, { message: 'invalid_session', url: '' });
  assert.equal(requestErrorCode(messageOnly), 'unexpected_response');
  assert.equal(isSessionInvalid(messageOnly), false);
});
