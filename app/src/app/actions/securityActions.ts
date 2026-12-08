import { authService } from '../../services/authService.ts';
import { accountService } from '../../services/accountService.ts';

import type { SessionRecord } from '../../core/session/sessionStorage.ts';

type Selection = SessionRecord | null | undefined;

export async function submitGoogleLink(record: Selection, body: Parameters<typeof authService.googleComplete>[0]) {
  if (!record || !body?.code || !body?.state || !body?.browserToken) throw new Error('invalid_google_link_session');
  await authService.googleComplete(body, record.id);
}

export async function submitGoogleUnlink(record: Selection, currentPassword: string, isCurrent: () => boolean) {
  if (!record) throw new Error('invalid_session');
  const proof = await authService.reauthenticate({ purpose: 'unlink_google', currentPassword }, record.id);
  if (!isCurrent()) return false;
  await accountService.unlinkGoogle({ reauthToken: proof.reauthToken }, record.id);
  return true;
}
