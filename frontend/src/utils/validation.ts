export interface ValidationResult {
  isValid: boolean;
  errors: Record<string, string>;
}

export const validateEmail = (email: string): string | null => {
  if (!email) return 'Email is required';
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    return 'Please enter a valid email address';
  }
  return null;
};

export const validatePassword = (password: string, isSignUp: boolean): string | null => {
  if (!password) return 'Password is required';
  if (isSignUp && password.length < 8) {
    return 'Password must be at least 8 characters';
  }
  return null;
};

export const validateAuthForm = (
  email: string,
  password: string,
  isSignUp: boolean
): ValidationResult => {
  const errors: Record<string, string> = {};

  const emailError = validateEmail(email);
  const passwordError = validatePassword(password, isSignUp);

  if (emailError) errors.email = emailError;
  if (passwordError) errors.password = passwordError;

  return {
    isValid: Object.keys(errors).length === 0,
    errors,
  };
};
