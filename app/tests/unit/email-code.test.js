import test from 'node:test';
import assert from 'node:assert/strict';
import { emailCodeIssue, isValidEmailCode, normalizeEmailCode } from '../../src/core/security/emailCode.ts';

test('email verification retains six-digit input and validation', () => {
  assert.equal(normalizeEmailCode('00a1234567'), '001234');
  assert.equal(isValidEmailCode('012345'), true);
  assert.equal(isValidEmailCode('12345'), false);
  assert.equal(isValidEmailCode('123456\n'), false);
  assert.equal(emailCodeIssue(''), 'codeRequired');
  assert.equal(emailCodeIssue('abcdef'), 'codeInvalid');
  assert.equal(emailCodeIssue('012345'), null);
});
