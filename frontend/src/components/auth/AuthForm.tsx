import React, { useState } from 'react';
import Input from '../common/Input';
import Button from '../common/Button';
import ErrorAlert from '../common/ErrorAlert';
import { useAuth } from '../../contexts/AuthContext';
import { validateAuthForm } from '../../utils/validation';
import { ApiError } from '../../types/auth.types';

const AuthForm: React.FC<{
  mode: 'signin' | 'signup';
  onToggleMode: () => void;
}> = ({ mode, onToggleMode }) => {
  const { signIn, signUp } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [touched, setTouched] = useState<Record<string, boolean>>({});
  const [apiError, setApiError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const isSignUp = mode === 'signup';
  const title = isSignUp ? 'Create Account' : 'Welcome Back';
  const submitText = isSignUp ? 'Sign Up' : 'Sign In';
  const toggleText = isSignUp
    ? 'Already have an account? Sign in'
    : "Don't have an account? Sign up";

  const handleBlur = (field: string) => {
    setTouched(prev => ({ ...prev, [field]: true }));

    const validation = validateAuthForm(email, password, isSignUp);
    setErrors(validation.errors);
  };

  const handleSubmit = async () => {
    setApiError(null);

    const validation = validateAuthForm(email, password, isSignUp);
    setErrors(validation.errors);
    setTouched({ email: true, password: true });

    if (!validation.isValid) return;

    setIsSubmitting(true);
    try {
      if (isSignUp) {
        await signUp(email, password);
      } else {
        await signIn(email, password);
      }
    } catch (error) {
      const apiErr = error as ApiError;
      setApiError(apiErr.message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleSubmit();
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 px-4">
      <div className="max-w-md w-full bg-white rounded-xl shadow-lg p-8">
        <h1 className="text-2xl font-bold text-gray-900 mb-6">{title}</h1>

        {apiError && <ErrorAlert message={apiError} />}

        <div onKeyPress={handleKeyPress}>
          <Input
            label="Email"
            type="email"
            value={email}
            onChange={setEmail}
            onBlur={() => handleBlur('email')}
            error={touched.email ? errors.email : undefined}
          />

          <Input
            label="Password"
            type="password"
            value={password}
            onChange={setPassword}
            onBlur={() => handleBlur('password')}
            error={touched.password ? errors.password : undefined}
          />

          <Button
            onClick={handleSubmit}
            fullWidth
            disabled={isSubmitting}
          >
            {isSubmitting ? 'Please wait...' : submitText}
          </Button>
        </div>

        <button
          onClick={onToggleMode}
          className="w-full mt-4 text-sm text-blue-600 hover:text-blue-700"
        >
          {toggleText}
        </button>
      </div>
    </div>
  );
};

export default AuthForm;
