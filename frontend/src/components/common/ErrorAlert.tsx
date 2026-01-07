import React from 'react';
import { AlertCircle } from 'lucide-react';

const ErrorAlert: React.FC<{ message: string }> = ({ message }) => (
  <div className="bg-red-50 border border-red-200 text-red-800 px-4 py-3 rounded-lg flex items-start gap-2 mb-4">
    <AlertCircle size={20} className="flex-shrink-0 mt-0.5" />
    <span className="text-sm">{message}</span>
  </div>
);

export default ErrorAlert;
