# Auth SPA - Complete Documentation

A production-ready React TypeScript authentication application with clean architecture, comprehensive type safety, and excellent UX.

## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Setup](#project-setup)
- [Folder Structure](#folder-structure)
- [Architecture Overview](#architecture-overview)
- [Code Organization](#code-organization)
- [API Integration](#api-integration)
- [State Management](#state-management)
- [Form Validation](#form-validation)
- [Error Handling](#error-handling)
- [Security Considerations](#security-considerations)
- [Development Guidelines](#development-guidelines)

---

## Features

✅ **User Authentication**
- Sign up with email/password
- Sign in with credentials
- Secure sign out
- Protected profile page

✅ **Form Validation**
- Progressive validation (on blur)
- Client-side validation before API calls
- Real-time error feedback
- Accessible error messages

✅ **Type Safety**
- Strict TypeScript throughout
- Type-safe API client
- Typed error handling
- No `any` types

✅ **User Experience**
- Loading states
- Error recovery
- Token persistence
- Smooth transitions
- Keyboard support (Enter key)

---

## Tech Stack

- **React 18** - UI library
- **TypeScript** - Type safety
- **Tailwind CSS** - Styling (utility classes)
- **Lucide React** - Icons
- **Vite** - Build tool

---

## Project Setup

### Prerequisites

- Node.js 16+ and npm/yarn
- Backend API running at `http://localhost:8080`

### Step-by-Step Installation

#### Using Vite

```bash
# 1. Install dependencies
npm install

# 2. Start development server
npm run dev
```

### Tailwind Configuration

**tailwind.config.js**
```javascript
/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {},
  },
  plugins: [],
}
```

**src/index.css**
```css
@tailwind base;
@tailwind components;
@tailwind utilities;

html, body, #root {
  height: 100%;
}
```

### Environment Configuration

Create a `.env` file (optional - for custom API URL):

```env
VITE_API_BASE_URL=http://localhost:8080
```

---

## Folder Structure

### Current Structure

```
auth-spa/
├── public/
│   └── favicon.ico
├── src/
│   ├── api/
│   │   └── client.ts              # API client with type-safe requests
│   ├── contexts/
│   │   └── AuthContext.tsx        # Auth state management
│   ├── components/
│   │   ├── common/
│   │   │   ├── Button.tsx         # Reusable button component
│   │   │   ├── Input.tsx          # Reusable input with validation
│   │   │   └── ErrorAlert.tsx     # Error display component
│   │   ├── auth/
│   │   │   └── AuthForm.tsx       # Sign in/up form
│   │   └── profile/
│   │       └── ProfilePage.tsx    # Protected profile page
│   ├── hooks/
│   │   └── useAuth.ts             # Auth context hook
│   ├── types/
│   │   └── auth.types.ts          # Auth-related types
│   ├── utils/
│   │   └── validation.ts          # Form validation logic
│   ├── App.tsx                     # Main app component
│   ├── main.tsx                    # Entry point
│   └── index.css                   # Global styles with Tailwind
├── .env                            # Environment variables
├── .gitignore
├── package.json
├── tsconfig.json
├── tailwind.config.js
├── postcss.config.cjs
└── README.md
```

---

## Architecture Overview

### High-Level Architecture

```
┌─────────────────────────────────────────────────┐
│                    App.tsx                       │
│  ┌───────────────────────────────────────────┐  │
│  │          AuthProvider (Context)           │  │
│  │  - Manages authentication state           │  │
│  │  - Provides auth methods globally         │  │
│  │  ┌─────────────────────────────────────┐  │  │
│  │  │         AuthRouter                   │  │  │
│  │  │  ┌────────────┐   ┌──────────────┐  │  │  │
│  │  │  │  AuthForm  │   │ ProfilePage  │  │  │  │
│  │  │  │ (public)   │   │ (protected)  │  │  │  │
│  │  │  └────────────┘   └──────────────┘  │  │  │
│  │  └─────────────────────────────────────┘  │  │
│  └───────────────────────────────────────────┘  │
└─────────────────────────────────────────────────┘
                      ↕
┌─────────────────────────────────────────────────┐
│              API Client (client.ts)              │
│  - Type-safe HTTP requests                       │
│  - Automatic token injection                     │
│  - Centralized error handling                    │
└─────────────────────────────────────────────────┘
                      ↕
┌─────────────────────────────────────────────────┐
│          Backend API (localhost:8080)            │
│  - /api/auth/signup                              │
│  - /api/auth/signin                              │
│  - /api/auth/signout                             │
│  - /api/me                                       │
└─────────────────────────────────────────────────┘
```

### Data Flow

```
User Action → Component → AuthContext → API Client → Backend
                                 ↓
                          Update State
                                 ↓
                          Re-render UI
```

---

## Code Organization

### 1. Types & Interfaces (`types/`)

**Purpose**: Central source of truth for data shapes

```typescript
// API response types
interface User {
  id: number;
  email: string;
}

interface AuthResponse extends User {
  token: string;
}

interface ErrorResponse {
  error: string;
}

type ApiError = {
  message: string;
  status?: number;
};
```

**Why this structure?**
- Matches OpenAPI spec exactly
- Type safety across the application
- Easy to update when API changes
- Self-documenting code

---

### 2. API Client (`api/client.ts`)

**Purpose**: Centralized HTTP communication layer

```typescript
class ApiClient {
  private async request<T>(endpoint: string, options: RequestInit): Promise<T>
  async signUp(email: string, password: string): Promise<AuthResponse>
  async signIn(email: string, password: string): Promise<AuthResponse>
  async getMe(): Promise<User>
  async signOut(): Promise<void>
}
```

**Key Features:**
- **Generic `request<T>` method**: Type-safe responses
- **Automatic token injection**: Reads from localStorage
- **Unified error handling**: Converts all errors to `ApiError`
- **Network error detection**: Distinguishes API vs network errors

**Design Decisions:**
- ✅ Class-based for encapsulation and state
- ✅ Private `request` method - all API calls go through it
- ✅ Throws `ApiError` consistently - predictable error handling
- ✅ Token from localStorage - automatic auth header

---

### 3. Auth Context (`contexts/AuthContext.tsx`)

**Purpose**: Global authentication state management

```typescript
interface AuthContextType {
  user: User | null;
  isLoading: boolean;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
}
```

**Responsibilities:**
1. Store current user state
2. Provide auth methods to all components
3. Persist/restore session on mount
4. Handle token lifecycle

**Why Context vs Redux?**
- ✅ Simpler for auth-only state
- ✅ No boilerplate
- ✅ Built into React
- ✅ Sufficient for this scale
- ❌ Would use Redux if: many feature slices, complex state updates, middleware needs

**Initialization Flow:**
```typescript
useEffect(() => {
  const initAuth = async () => {
    const token = localStorage.getItem('token');
    if (token) {
      try {
        const userData = await api.getMe();
        setUser(userData);
      } catch {
        localStorage.removeItem('token'); // Invalid token
      }
    }
    setIsLoading(false);
  };
  initAuth();
}, []);
```

---

### 4. Form Validation (`utils/validation.ts`)

**Purpose**: Client-side validation before API calls

```typescript
interface ValidationResult {
  isValid: boolean;
  errors: Record<string, string>;
}

const validateAuthForm = (
  email: string,
  password: string,
  isSignUp: boolean
): ValidationResult
```

**Validation Rules:**
- **Email**: Required, valid format (regex)
- **Password**: Required, 8+ chars for sign-up only

**Progressive Validation Strategy:**
```typescript
const [errors, setErrors] = useState<Record<string, string>>({});
const [touched, setTouched] = useState<Record<string, boolean>>({});

// Only show errors for touched fields
{touched.email && errors.email && <ErrorMessage />}
```

**Why progressive?**
- ✅ Better UX - no errors on pristine fields
- ✅ User-initiated - validates on blur
- ✅ Immediate feedback - validates on submit
- ❌ Not real-time - doesn't validate every keystroke (less annoying)

---

### 5. Components

#### Reusable Components (`components/common/`)

**Input Component**
```typescript
const Input: React.FC<{
  label: string;
  type: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  onBlur?: () => void;
}>
```

**Features:**
- Accessible labels
- Error state styling
- Error icon + message
- Controlled component pattern

**Button Component**
```typescript
const Button: React.FC<{
  children: ReactNode;
  onClick?: () => void;
  type?: 'button' | 'submit';
  variant?: 'primary' | 'secondary';
  disabled?: boolean;
  fullWidth?: boolean;
}>
```

**Features:**
- Variant support (primary/secondary)
- Disabled state with visual feedback
- Loading state support
- Full-width option

**ErrorAlert Component**
```typescript
const ErrorAlert: React.FC<{ message: string }>
```

**Features:**
- Prominent error display
- Icon for visual scanning
- Accessible color contrast

---

#### AuthForm Component (`components/auth/`)

**Purpose**: Unified sign-in and sign-up form

**Props:**
```typescript
{
  mode: 'signin' | 'signup';
  onToggleMode: () => void;
}
```

**State Management:**
```typescript
const [email, setEmail] = useState('');
const [password, setPassword] = useState('');
const [errors, setErrors] = useState<Record<string, string>>({});
const [touched, setTouched] = useState<Record<string, boolean>>({});
const [apiError, setApiError] = useState<string | null>(null);
const [isSubmitting, setIsSubmitting] = useState(false);
```

**Submission Flow:**
```typescript
1. Clear previous API errors
2. Validate all fields
3. Mark all fields as touched
4. If invalid, show errors and return
5. Set loading state
6. Call API (signUp or signIn)
7. On success: AuthContext updates, user is redirected
8. On failure: Show API error
9. Clear loading state
```

**Why single component for both modes?**
- ✅ DRY - shared logic and UI
- ✅ Easy mode switching - no navigation
- ✅ Consistent validation
- ✅ Less code duplication
- ❌ Could separate if: very different UIs or complex logic per mode

---

#### ProfilePage Component (`components/profile/`)

**Purpose**: Protected user profile view

**Features:**
- Display user information
- Sign out functionality
- Navigation bar
- Formatted data display

**Route Protection:**
```typescript
// In AuthRouter
if (user) {
  return <ProfilePage />;
}
return <AuthForm />;
```

---

## API Integration

### Request Flow

```typescript
Component
   ↓
AuthContext method (signIn/signUp/signOut)
   ↓
API Client method
   ↓
Private request<T> method
   ↓ (adds headers, including token)
fetch()
   ↓
Response handling
   ↓ (parse JSON, check status)
Return typed data OR throw ApiError
   ↓
AuthContext updates state
   ↓
UI re-renders
```

### Error Handling Strategy

**Three error types:**

1. **Network Errors** (no response)
```typescript
catch (error) {
  if (!(error as ApiError).message) {
    throw {
      message: 'Network error. Please check your connection.'
    };
  }
}
```

2. **API Errors** (4xx, 5xx)
```typescript
if (!response.ok) {
  const error = await response.json();
  throw {
    message: error.error || 'Request failed',
    status: response.status,
  };
}
```

3. **Unexpected Errors**
```typescript
// Re-throw formatted errors
throw error;
```

### Token Management

**Storage:**
```typescript
localStorage.setItem('token', response.token);
```

**Injection:**
```typescript
headers: {
  'Content-Type': 'application/json',
  ...(token && { Authorization: `Bearer ${token}` }),
}
```

**Cleanup:**
```typescript
const signOut = async () => {
  try {
    await api.signOut();
  } finally {
    localStorage.removeItem('token'); // Always cleanup
    setUser(null);
  }
};
```

---

## State Management

### Auth State Structure

```typescript
{
  user: User | null,      // Current authenticated user
  isLoading: boolean,     // Initial auth check
}
```

**State Transitions:**

```
Initial: { user: null, isLoading: true }
   ↓
Check localStorage for token
   ↓
Token exists?
   ├─ Yes → Fetch user → { user: User, isLoading: false }
   └─ No → { user: null, isLoading: false }
```

### Component State

**AuthForm:**
```typescript
{
  email: string,
  password: string,
  errors: Record<string, string>,
  touched: Record<string, boolean>,
  apiError: string | null,
  isSubmitting: boolean
}
```

**ProfilePage:**
```typescript
{
  isSigningOut: boolean
}
```

---

## Form Validation

### Validation Rules

**Email:**
- Required
- Valid email format (RFC 5322 simplified)
- Regex: `/^[^\s@]+@[^\s@]+\.[^\s@]+$/`

**Password:**
- Required
- Minimum 8 characters (sign-up only)

### Validation Timing

```typescript
┌─────────────────────────────────────────┐
│  User types in field (no validation)     │
└─────────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────────┐
│  User tabs out (onBlur)                  │
│  → Mark field as "touched"               │
│  → Run validation                        │
│  → Show errors if any                    │
└─────────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────────┐
│  User clicks submit                      │
│  → Mark ALL fields as "touched"          │
│  → Run validation                        │
│  → Block submit if invalid               │
└─────────────────────────────────────────┘
```

### Why This Approach?

✅ **Progressive disclosure**: Errors appear gradually
✅ **User-initiated**: Validation happens on blur (user action)
✅ **Not aggressive**: Doesn't validate every keystroke
✅ **Clear feedback**: All errors visible on submit
❌ **Not real-time**: Can't see errors clear as you type

**Alternative approaches:**
- **Real-time**: Validate on every keystroke (too aggressive)
- **Submit-only**: Validate only on submit (delayed feedback)
- **Debounced**: Validate after pause in typing (complex)

---

## Error Handling

### Error Display Strategy

**1. Field-level errors** (validation)
```typescript
<Input
  error={touched.email ? errors.email : undefined}
/>
```
- Shown inline below field
- Only for touched fields
- Red border + icon + message

**2. API errors** (server)
```typescript
{apiError && <ErrorAlert message={apiError} />}
```
- Shown at top of form
- Prominent red alert box
- Persistent until next submission

### Error Recovery

**Invalid token on mount:**
```typescript
try {
  const userData = await api.getMe();
  setUser(userData);
} catch {
  localStorage.removeItem('token'); // Silent cleanup
}
```

**Sign-out failure:**
```typescript
try {
  await api.signOut();
} finally {
  // Always cleanup locally, even if API fails
  localStorage.removeItem('token');
  setUser(null);
}
```

**Network errors:**
```typescript
throw {
  message: 'Network error. Please check your connection.'
};
```

---

## Security Considerations

### ✅ Implemented

1. **Token storage**: localStorage (acceptable for demo)
2. **Automatic token injection**: Bearer token in headers
3. **Token cleanup on errors**: Invalid tokens removed
4. **No sensitive data in state**: Only user ID and email
5. **HTTPS recommended**: Use HTTPS in production

### ⚠️ Production Recommendations

1. **Use HttpOnly cookies**: More secure than localStorage
2. **Implement CSRF protection**: With cookie-based auth
3. **Add refresh tokens**: Short-lived access tokens
4. **Rate limiting**: Prevent brute force
5. **Password strength indicator**: Visual feedback
6. **2FA support**: Optional second factor
7. **Session timeout**: Auto-logout after inactivity
8. **XSS protection**: Sanitize any user-generated content

### 🔒 Token Security

**Current (localStorage):**
- ✅ Simple implementation
- ✅ Persists across tabs
- ❌ Vulnerable to XSS attacks
- ❌ Accessible to JavaScript

**Better (HttpOnly cookies):**
- ✅ Not accessible to JavaScript
- ✅ Automatic CSRF protection possible
- ✅ More secure
- ❌ More complex setup

---

## Development Guidelines

### Linting & Formatting

We use **ESLint** (TypeScript + React) and **Prettier** for consistent style and quality. The repository includes the following config files:

- `.eslintrc.cjs` — ESLint configuration (includes `ignorePatterns` for build/artifact folders)
- `.prettierrc` — Prettier configuration
- `.eslintignore` — legacy ignore file (ESLint recommends `ignorePatterns` in config; the project uses both for compatibility)

Available npm scripts:

- `npm run lint` — run ESLint on `src/**/*.{ts,tsx,js,jsx}`
- `npm run lint:fix` — run ESLint with `--fix` to auto-fix fixable issues
- `npm run format` — run Prettier to rewrite files with the configured style
- `npm run lint:docker` — run lint inside Docker (uses `node:18-alpine` and runs `npm ci` before linting)
- `npm run lint:docker:fix` — same as above but runs `npm run lint:fix` inside Docker

How to run locally:

```bash
# install deps
npm install

# run lint
npm run lint

# auto-fix fixable problems
npm run lint:fix

# format files
npm run format
```

Run lint inside Docker (no local Node required):

```bash
npm run lint:docker
npm run lint:docker:fix
```

CI recommendation (GitHub Actions example):

```yaml
# .github/workflows/lint.yml
name: Lint
on: [push, pull_request]
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 18
      - run: npm ci
      - run: npm run lint
      - run: npm run format -- --check

### Adding New Features

#### 1. New API Endpoint

```typescript
// 1. Add type in types/auth.types.ts
interface UpdateProfileRequest {
  name: string;
}

// 2. Add method in api/client.ts
async updateProfile(name: string): Promise<User> {
  return this.request<User>('/api/me', {
    method: 'PATCH',
    body: JSON.stringify({ name }),
  });
}

// 3. Add context method in contexts/AuthContext.tsx
const updateProfile = async (name: string) => {
  const updatedUser = await api.updateProfile(name);
  setUser(updatedUser);
};

// 4. Use in component
const { updateProfile } = useAuth();
await updateProfile('New Name');
```

#### 2. New Protected Route

```typescript
// 1. Create new component
const SettingsPage: React.FC = () => {
  const { user } = useAuth();
  return <div>Settings for {user?.email}</div>;
};

// 2. Add to AuthRouter
const AuthRouter = () => {
  const { user, isLoading } = useAuth();
  const [currentPage, setCurrentPage] = useState<'profile' | 'settings'>('profile');

  if (!user) return <AuthForm />;

  return currentPage === 'profile' 
    ? <ProfilePage onNavigate={setCurrentPage} />
    : <SettingsPage onNavigate={setCurrentPage} />;
};
```

#### 3. New Form Field

```typescript
// 1. Add validation function
const validateName = (name: string): string | null => {
  if (!name) return 'Name is required';
  if (name.length < 2) return 'Name must be at least 2 characters';
  return null;
};

// 2. Add to form state
const [name, setName] = useState('');

// 3. Add to component
<Input
  label="Name"
  type="text"
  value={name}
  onChange={setName}
  onBlur={() => handleBlur('name')}
  error={touched.name ? errors.name : undefined}
/>
```

### Testing Guidelines

**Unit Tests:**
```typescript
// Validation functions
describe('validateEmail', () => {
  it('should reject empty email', () => {
    expect(validateEmail('')).toBe('Email is required');
  });
});

// API client
describe('ApiClient', () => {
  it('should include auth token in requests', async () => {
    localStorage.setItem('token', 'test-token');
    // Mock fetch and verify headers
  });
});
```

**Integration Tests:**
```typescript
// Auth flow
describe('Authentication', () => {
  it('should sign in and show profile', async () => {
    render(<App />);
    
    fireEvent.change(screen.getByLabelText('Email'), {
      target: { value: 'test@example.com' }
    });
    fireEvent.change(screen.getByLabelText('Password'), {
      target: { value: 'password123' }
    });
    fireEvent.click(screen.getByText('Sign In'));
    
    await waitFor(() => {
      expect(screen.getByText('My Profile')).toBeInTheDocument();
    });
  });
});
```

### Code Style

**TypeScript:**
- Use explicit return types for functions
- Prefer interfaces over types for objects
- Use `const` assertions for constant objects

**React:**
- Functional components only
- Use hooks for state and effects
- Extract complex logic into custom hooks

**Naming:**
- Components: PascalCase (`AuthForm`)
- Hooks: camelCase with "use" prefix (`useAuth`)
- Constants: UPPER_SNAKE_CASE (`API_BASE`)
- Types/Interfaces: PascalCase (`User`, `ApiError`)

---

## Troubleshooting

### Common Issues

**1. "Cannot read properties of null"**
- Check `useAuth()` is inside `<AuthProvider>`
- Verify component has access to context

**2. "Network error" on all requests**
- Verify backend is running on `http://localhost:8080`
- Check CORS is configured on backend
- Inspect browser console for actual error

**3. Token not persisting**
- Check localStorage is enabled in browser
- Verify token is being saved: `localStorage.getItem('token')`
- Check browser privacy settings (incognito may block)

**4. Validation not working**
- Verify `onBlur` is triggered
- Check `touched` state is updating
- Console.log validation errors

**5. Styles not applying**
- Verify Tailwind is configured correctly
- Check `index.css` imports Tailwind directives
- Run `npx tailwindcss -i ./src/index.css -o ./dist/output.css --watch`

---

## Future Enhancements

### Recommended Next Steps

1. **Add password reset flow**
2. **Implement email verification**
3. **Add "Remember Me" checkbox**
4. **Social login (Google, GitHub)**
5. **Profile editing**
6. **Password change**
7. **Account deletion**
8. **Session management (view active sessions)**

### Scalability Considerations

**When to refactor:**
- **5+ routes**: Add React Router
- **10+ API endpoints**: Add API hooks pattern
- **Complex state**: Consider Redux Toolkit
- **Real-time features**: Add WebSocket support
- **File uploads**: Add multipart/form-data support

---

## License

MIT

## Support

For issues or questions, please open an issue on GitHub or contact the development team.