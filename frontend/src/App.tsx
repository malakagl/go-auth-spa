import React, { useState } from 'react';
import { AuthProvider, useAuth } from './contexts/AuthContext';
import AuthForm from './components/auth/AuthForm';
import ProfilePage from './components/profile/ProfilePage';

const AuthRouter: React.FC<{
  authMode: 'signin' | 'signup';
  setAuthMode: (mode: 'signin' | 'signup') => void;
}> = ({ authMode, setAuthMode }) => {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="text-gray-600">Loading...</div>
      </div>
    );
  }

  if (user) {
    return <ProfilePage />;
  }

  return (
    <AuthForm
      mode={authMode}
      onToggleMode={() => setAuthMode(authMode === 'signin' ? 'signup' : 'signin')}
    />
  );
};

const App: React.FC = () => {
  const [authMode, setAuthMode] = useState<'signin' | 'signup'>('signin');

  return (
    <AuthProvider>
      <AuthRouter authMode={authMode} setAuthMode={setAuthMode} />
    </AuthProvider>
  );
};

export default App;
