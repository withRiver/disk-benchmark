import React, { useState } from 'react';
import { CleanupDialog } from './CleanupDialog';
import { CleanupProgress } from './CleanupProgress';
import { cleanupService, CleanupScanResponse } from '../../services/cleanup';

interface CleanupButtonProps {
  disabled?: boolean;
  onCleanupComplete?: () => void;
  className?: string;
}

export const CleanupButton: React.FC<CleanupButtonProps> = ({
  disabled = false,
  onCleanupComplete,
  className = ''
}) => {
  const [scanning, setScanning] = useState(false);
  const [showDialog, setShowDialog] = useState(false);
  const [showProgress, setShowProgress] = useState(false);
  const [scanResult, setScanResult] = useState<CleanupScanResponse | null>(null);
  const [taskId, setTaskId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const generateTaskId = (): string => {
    return `cleanup-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
  };

  const handleScan = async () => {
    setScanning(true);
    setError(null);
    
    try {
      const result = await cleanupService.scanFiles({
        directories: ['/tmp', '/data/workspace'],
        max_age_hours: 0,
        include_locked: true
      });
      
      if (result.success) {
        setScanResult(result);
        setShowDialog(true);
      } else {
        setError('扫描失败，请重试');
      }
    } catch (err) {
      console.error('Scan failed:', err);
      setError('扫描失败，请检查网络连接');
    } finally {
      setScanning(false);
    }
  };

  const handleConfirmCleanup = async () => {
    if (!scanResult) return;
    
    const newTaskId = generateTaskId();
    setTaskId(newTaskId);
    setShowDialog(false);
    setShowProgress(true);
    setError(null);
    
    try {
      const result = await cleanupService.executeCleanup({
        operation_id: scanResult.data.operation_id,
        task_id: newTaskId,
        confirm: true
      });
      
      if (!result.success) {
        setError('清理操作启动失败');
        setShowProgress(false);
      }
    } catch (err) {
      console.error('Cleanup execution failed:', err);
      setError('清理操作启动失败，请重试');
      setShowProgress(false);
    }
  };

  const handleCleanupComplete = () => {
    setShowProgress(false);
    setTaskId(null);
    setScanResult(null);
    onCleanupComplete?.();
  };

  const handleCancel = () => {
    setShowDialog(false);
    setScanResult(null);
    setError(null);
  };

  const handleProgressClose = () => {
    setShowProgress(false);
    setTaskId(null);
  };

  return (
    <>
      <button
        onClick={handleScan}
        disabled={disabled || scanning}
        className={`
          px-4 py-2 rounded-md font-medium transition-colors duration-200
          ${disabled || scanning
            ? 'bg-gray-300 text-gray-500 cursor-not-allowed'
            : 'bg-red-600 hover:bg-red-700 text-white'
          }
          ${className}
        `}
        title={disabled ? '测试进行中，无法清理' : '清理测试文件'}
      >
        {scanning ? (
          <span className="flex items-center">
            <svg className="animate-spin -ml-1 mr-2 h-4 w-4 text-current" fill="none" viewBox="0 0 24 24">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            扫描中...
          </span>
        ) : (
          '清理测试文件'
        )}
      </button>

      {error && (
        <div className="mt-2 p-2 bg-red-100 border border-red-400 text-red-700 rounded">
          {error}
        </div>
      )}

      {showDialog && scanResult && (
        <CleanupDialog
          scanResult={scanResult}
          onConfirm={handleConfirmCleanup}
          onCancel={handleCancel}
        />
      )}

      {showProgress && taskId && (
        <CleanupProgress
          taskId={taskId}
          onComplete={handleCleanupComplete}
          onClose={handleProgressClose}
        />
      )}
    </>
  );
};