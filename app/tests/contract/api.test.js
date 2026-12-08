import test from 'node:test';
import assert from 'node:assert/strict';
import { request } from '../../src/core/http/request.ts';
import { api } from '../../src/core/http/api.ts';
import { authService } from '../../src/services/authService.ts';
import { sessionService } from '../../src/services/sessionService.ts';
import { notificationService } from '../../src/services/notificationService.ts';
const date='2026-01-01T00:00:00Z';
const fixtureSession={id:'42',createdAt:date,mode:'short',authMethod:'password',userAgent:'fixture',current:true,idleTimeoutSeconds:1800,authenticatedAt:date,lastSeenAt:date,idleExpiresAt:'2026-01-01T00:30:00Z',expiresAt:'2026-01-01T12:00:00Z'};
const fixtureLogin={transport:'cookie',session:fixtureSession,expiresAt:fixtureSession.expiresAt,user:{id:'7',email:'a@example.invalid',displayName:'Fixture',emailVerified:true,hasPassword:true}};
test('browser uses explicit cookie issuance and selector; never Authorization', async () => {
  const original=globalThis.fetch;
  const calls=[];
  globalThis.fetch=async (path,options)=>{
    calls.push({path,...options});
    const payload=path==='/api/v1/auth/session'?{status:'active',session:fixtureSession}
      :path==='/api/v1/auth/google/start'?{authorizationUrl:'https://accounts.google.com/o/oauth2/v2/auth?state=fixture',browserToken:'fixture',expiresIn:'600'}
      :path==='/api/v1/auth/login'?fixtureLogin
      :path==='/api/v1/auth/google/complete'?(options.headers['X-Bescom-Session']?{status:'google_linked',signInRequired:true}:fixtureLogin)
      :path==='/api/v1/auth/logout'?{status:'logged_out'}
      :path==='/api/v1/auth/register'?{status:'verification_required',browserToken:'fixture',expiresAt:date,resendUntil:date,retryAfter:60}
      :{status:'ok'};
    return {ok:true,headers:new Headers(),json:async()=>payload};
  };
  try {
    await authService.login({identifier:'a@example.invalid',password:'fixture',staySignedIn:false});
    await authService.googleComplete({code:'fixture',state:'fixture',browserToken:'fixture'});
    await authService.googleComplete({code:'fixture',state:'fixture',browserToken:'fixture'},'42');
    await authService.googleStart('link','42');
    await sessionService.session('42');
    await sessionService.logout('42');
    await authService.register({email:'a@example.invalid'});
    assert.equal(calls.length,7);
    for(const c of calls){
      assert.equal(c.credentials,'same-origin');
      assert.equal(c.redirect,'error');
      assert.equal(c.headers.Authorization,undefined);
    }
    for(const c of calls.slice(0,2)){
      assert.equal(c.headers['X-Bescom-Transport'],'cookie');
      assert.equal(c.headers['X-Bescom-Session'],undefined);
    }
    for(const c of calls.slice(2,6)){
      assert.equal(c.headers['X-Bescom-Session'],'42');
      assert.equal(c.headers['X-Bescom-Transport'],undefined);
    }
    assert.equal(calls[6].headers['X-Bescom-Session'],undefined);
    assert.equal(calls[6].headers['X-Bescom-Transport'],undefined);
    assert.throws(()=>api.session('secret-bearer'),/invalid_session_id/);
    await assert.rejects(()=>api.issuance.post('/me',{}),/invalid_session_transport/);
    assert.equal(calls.length,7);
  } finally { globalThis.fetch=original; }
});

test('HTTP transport rejects non-API and cross-origin paths before fetch', async () => {
  const original = globalThis.fetch;
  let sent = 0;
  globalThis.fetch = async () => { sent++; throw new Error('unexpected fetch'); };
  try {
    for (const path of ['https://example.invalid/api/v1/me','//example.invalid/api/v1/me','//bescom.invalid/api/v1/me','/api/v1/../../outside','/auth/google/callback','/api/v1/me#proof','/api/v1/\\\\example.invalid']) {
      await assert.rejects(() => request(path), /invalid_api_path/);
    }
    assert.equal(sent,0);
  } finally { globalThis.fetch = original; }
});

test('request preserves cancellation before fetch and during response body read',async()=>{
  const original=globalThis.fetch;
  let calls=0;
  const controller=new AbortController();
  try {
    globalThis.fetch=async()=>{calls++;throw new Error('unexpected fetch')};
    controller.abort();
    await assert.rejects(()=>api.public.get('/me',{signal:controller.signal}),{name:'AbortError'});
    assert.equal(calls,0);
    const bodyController=new AbortController();
    globalThis.fetch=async(path,options)=>({
      ok:false,status:401,headers:new Headers(),
      json:async()=>{bodyController.abort();options.signal.throwIfAborted()},
    });
    await assert.rejects(()=>api.public.get('/me',{signal:bodyController.signal}),{name:'AbortError'});
    globalThis.fetch=async()=>({ok:false,status:401,headers:new Headers({'X-Request-ID':'fixture-id'}),json:async()=>{throw new SyntaxError('invalid JSON')}});
    await assert.rejects(()=>api.public.get('/me'),err=>err.code==='unexpected_response'&&err.status===401&&err.requestId==='fixture-id'&&!err.isSessionInvalid());
  }finally{globalThis.fetch=original}
});

test('session and preference mutations reject ambiguous success responses',async()=>{
  const original=globalThis.fetch;
  let data={status:'ok'};
  globalThis.fetch=async()=>({ok:true,headers:new Headers(),json:async()=>data});
  try{
    for(const operation of [()=>sessionService.logout('42'),()=>sessionService.activity('42'),()=>sessionService.revokeSession('43','42'),()=>sessionService.revokeAll('42'),()=>sessionService.revokeOthers('42')]){
      await assert.rejects(operation,/unexpected_response/);
    }
    data={status:'sessions_revoked',count:0};
    assert.deepEqual(await sessionService.revokeOthers('42'),data);
    data={...data,count:-1};
    await assert.rejects(()=>sessionService.revokeAll('42'),/unexpected_response/);
    data={deliveryAvailable:false,preferences:[{topic:'team_invitation',group:'Team',label:'Invitation',email:false,inApp:true}]};
    const body={topic:'team_invitation',channel:'email',enabled:true};
    await assert.rejects(()=>notificationService.update(body,'42'),/unexpected_response/);
    data.preferences[0].email=true;
    assert.deepEqual(await notificationService.update(body,'42'),data);
  }finally{globalThis.fetch=original}
});
