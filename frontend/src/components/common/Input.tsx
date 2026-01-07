import React from 'react';

const Input: React.FC<{
  label: string;
  type: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  onBlur?: () => void;
}> = ({ label, type, value, onChange, error, onBlur }) => (
  <div className="mb-4">
    <label className="block text-sm font-medium text-gray-700 mb-1">
      {label}
    </label>
    <input
      type={type}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      onBlur={onBlur}
      className={`w-full px-3 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 ${
        error ? 'border-red-500' : 'border-gray-300'
      }`}
    />
    {error && (
      <p className="mt-1 text-sm text-red-600">
        {error}
      </p>
    )}
  </div>
);

export default Input;
