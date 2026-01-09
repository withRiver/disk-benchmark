import { useState } from 'react';
import type { DiskInfo, TestType, CreateTaskRequest } from '../../types';
import DiskSelector from './DiskSelector';
import TestTypeSelector from './TestTypeSelector';

interface TestConfigProps {
  disks: DiskInfo[];
  onSubmit: (config: CreateTaskRequest) => void;
  isLoading: boolean;
  disabled?: boolean;
}

function TestConfig({ disks, onSubmit, isLoading, disabled }: TestConfigProps) {
  const [selectedDisk, setSelectedDisk] = useState<string>(disks[0]?.path || '');
  const [selectedTestType, setSelectedTestType] = useState<TestType>('bandwidth');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedDisk) return;

    onSubmit({
      disk_path: selectedDisk,
      test_type: selectedTestType,
    });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <DiskSelector
        disks={disks}
        value={selectedDisk}
        onChange={setSelectedDisk}
        disabled={disabled}
      />

      <TestTypeSelector
        value={selectedTestType}
        onChange={setSelectedTestType}
        disabled={disabled}
      />

      <div className="flex justify-end">
        <button
          type="submit"
          disabled={isLoading || disabled || !selectedDisk}
          className="px-6 py-2.5 bg-blue-600 text-white font-medium rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:bg-gray-400 disabled:cursor-not-allowed transition-colors"
        >
          {isLoading ? (
            <span className="flex items-center">
              <svg className="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
              </svg>
              启动中...
            </span>
          ) : (
            '开始测试'
          )}
        </button>
      </div>
    </form>
  );
}

export default TestConfig;
