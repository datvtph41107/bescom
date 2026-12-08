import { routePublic, routePrivate } from '~/config/routes.config.ts';
import { useLayoutEffect, useRef } from 'react';
import { staleOperation } from './useAction.ts';
import { captureVerificationRequest } from './verification-request.js';

// Password and Google share session acceptance. A stale route cannot select a new session.
export function usePrimaryLogin({
  page, pageRef, routeRevision, revisionRef, selectedRef, restoreRevision, email, staySignedIn, perform, onSession,
}) {
  const revision = useRef(0);
  useLayoutEffect(() => () => { revision.current++; }, []);
  function clear() { revision.current++; }
  function capture(origin) {
    return captureVerificationRequest({ revision, revisionRef, pageRef, selectedRef, page: origin, routeRevision, restoreRevision }).current;
  }
  function accept(data, current = () => true) {
    return onSession(data, current);
  }
  function signIn(password) {
    const current = capture(page === routePrivate.switchAccount.id ? routePrivate.switchAccount.id : routePublic.signIn.id);
    return perform(async () => {
      const { submitLogin } = await import('../app/actions/authActions.ts');
      if (!current()) return staleOperation;
      const data = await submitLogin({ email, password, staySignedIn });
      return accept(data, current);
    }, undefined, { isCurrent: current });
  }
  return { clear, accept, signIn };
}
