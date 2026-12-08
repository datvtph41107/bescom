import { newPasswordIssue } from '../../core/security/password.ts';
import { authService } from '../../services/authService.ts';


type RegistrationInput = Omit<Parameters<typeof authService.register>[0], 'email'> & { address: string };
type LoginInput = Omit<Parameters<typeof authService.login>[0], 'identifier'> & { email: string };

export async function submitRegistration({ username, address, password }: RegistrationInput) {
  if (newPasswordIssue(password)) throw new Error('invalid_new_password');
  return authService.register({ username: username.trim(), email: address, password });
}

export async function submitLogin({ email, password, staySignedIn }: LoginInput) {
  return authService.login({ identifier: email.trim(), password, staySignedIn });
}

export async function submitPasswordReset({ email, resetToken, password }: Parameters<typeof authService.reset>[0]) {
  if (newPasswordIssue(password)) throw new Error('invalid_new_password');
  return authService.reset({email,resetToken,password});
}
