import { useResources } from '../../../../core/i18n/index.js';
import React from 'react';
import { currentPasswordIssue, currentPasswordRules } from '../../../../core/validation/identity.js';
import { useFormValidation } from '../../../../hooks/useFormValidation.js';
import { InputField } from '../../../../components/ui/Input/index.js';

export default function TeamReauthentication({hasPassword,password,setPassword,busy}) {
  const copy = useResources($ => $.teams.TeamReauthentication);
  const form = useFormValidation({password},currentPasswordRules);
  if (!hasPassword) return <p>{copy.set_a_bescom_password_in}</p>;
  return <InputField label={copy.current_password_required} required type="password" autoComplete="current-password" disabled={busy}
    {...form.field('password', e=>setPassword(e.target.value))} name="currentPassword"/>;
}
export function canReauthenticate(hasPassword,password) {
  return Boolean(hasPassword && !currentPasswordIssue(password));
}
