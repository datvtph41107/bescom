// Email verification uses a six-digit code, independent of any authenticator.
export function normalizeEmailCode(value: string): string {
    return value.replace(/[^0-9]/g, '').slice(0, 6);
}
export function isValidEmailCode(value: unknown): boolean {
    return typeof value === 'string' && value.length === 6 && /^[0-9]{6}$/.test(value);
}
export function emailCodeIssue(value: unknown) {
    if (!value) return 'codeRequired';
    return isValidEmailCode(value) ? null : 'codeInvalid';
}
