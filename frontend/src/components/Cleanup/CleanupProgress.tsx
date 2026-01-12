import React, { useState, useEffect } from 'react';
import { wsClient, CleanupProgressPayload, CleanupResultPayload, CleanupCancelledPayload } from '../../services/websocket';
import { cleanupService } from '../../services/cleanup';

interface CleanupProgressProps {
  taskId: string;
  onComplete: () => void;
  onClose: () => void;
}

interface ProgressData {
  operation_id: string;
  phase: string;
  current_step: number;
  total_steps: number;
  percent_complete: number;
  files_deleted: number;
  files_failed: number;
  space_freed: number;
  current_file?: string;
}

interface ResultData {
  success: boolean;
  operation_id: string;
  status: string;
  summary: {
    total_files: number;
    deleted_files: number;
    failed_files: number;
    space_freed: number;
    duration: number;
  };
  errors: Array<{
    code: string;
    message: string;
    file_path: string;
    timestamp: string;
    recoverable: boolean;
  }>;
  performance: {
    total_duration: number;
    scan_duration: number;
    deletion_duration: number;
    files_per_second: number;
    bytes_per_second: number;
  };
  report_path: string;
}

export const CleanupProgress: React.FC<CleanupProgressProps> = ({
  taskId,
  onComplete,
  onClose
}) => {
  const [progress, setProgress] = useState<ProgressData | null>(null);
  const [result, setResult] = useState<ResultData | null>(null);
  const [isComplete, setIsComplete] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [isCancelled, setIsCancelled] = useState(false);
  const [operationId, setOperationId] = useState<string | null>(null);
  const [isCancelling, setIsCancelling] = useState(false);

  const handleCancel = async () => {
    if (!operationId || isCancelling) return;
    
    setIsCancelling(true);
    try {
      await cleanupService.cancelCleanup(operationId);
      // The cancellation will be handled by WebSocket message
    } catch (err) {
      console.error('Failed to cancel cleanup:', err);
      setError('取消操作失败，请重试');
    } finally {
      setIsCancelling(false);
    }
  };

  useEffect(() => {
    // Set up WebSocket handlers for cleanup messages
    wsClient.setHandlers({
      onCleanupProgress: (payload: CleanupProgressPayload) => {
        setOperationId(payload.operation_id);
        setProgress({
          operation_id: payload.operation_id,
          phase: payload.phase,
          current_step: payload.current_step,
          total_steps: payload.total_steps,
          percent_complete: payload.percent_complete,
          files_deleted: payload.files_deleted,
          files_failed: payload.files_failed,
          space_freed: payload.space_freed,
          current_file: payload.current_file
        });
      },
      onCleanupResult: (payload: CleanupResultPayload) => {
        setResult(payload);
        setIsComplete(true);
        // Auto-close after 3 seconds if successful
        if (payload.success) {
          setTimeout(() => onComplete(), 3000);
        }
      },
      onCleanupError: (payload) => {
        setError(payload.message || '清理操作失败');
        setIsComplete(true);
      },
      onCleanupCancelled: (payload: CleanupCancelledPayload) => {
        setIsCancelled(true);
        setIsComplete(true);
        setError(`清理操作已取消: ${payload.reason}`);
      }
    });

    // Connect WebSocket with the task ID
    wsClient.connect(taskId);

    return () => {
      // Don't disconnect here as other components might be using it
      // Just clear the handlers for cleanup messages
      wsClient.setHandlers({
        onCleanupProgress: undefined,
        onCleanupResult: undefined,
        onCleanupError: undefined,
        onCleanupCancelled: undefined
      });
    };
  }, [taskId, onComplete]);

  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const formatDuration = (seconds: number): string => {
    if (seconds < 60) {
      return `${seconds.toFixed(1)}秒`;
    }
    const minutes = Math.floor(seconds / 60);
    const remainingSeconds = seconds % 60;
    return `${minutes}分${remainingSeconds.toFixed(0)}秒`;
  };

  const getPhaseText = (phase: string): string => {
    switch (phase) {
      case 'SCANNING': return '扫描文件中...';
      case 'CONFIRMING': return '等待确认...';
      case 'CLEANING': return '清理文件中...';
      case 'COMPLETED': return '清理完成';
      case 'FAILED': return '清理失败';
      case 'CANCELLED': return '已取消';
      default: return phase;
    }
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl max-w-md w-full mx-4">
        {/* Header */}
        <div className="px-6 py-4 border-b border-gray-200">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-semibold text-gray-900">
              {isComplete 
                ? (error ? '清理失败' : isCancelled ? '清理已取消' : '清理完成')
                : progress ? getPhaseText(progress.phase) : '正在初始化...'
              }
            </h2>
            <div className="flex items-center space-x-2">
              {!isComplete && !isCancelling && operationId && (
                <button
                  onClick={handleCancel}
                  className="text-red-600 hover:text-red-800 text-sm font-medium"
                  title="取消清理操作"
                >
                  取消
                </button>
              )}
              {isCancelling && (
                <span className="text-sm text-gray-500">取消中...</span>
              )}
              {!isComplete && (
                <button
                  onClick={onClose}
                  className="text-gray-400 hover:text-gray-600"
                >
                  <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              )}
            </div>
          </div>
        </div>

        {/* Content */}
        <div className="px-6 py-4">
          {error ? (
            <div className="text-center py-4">
              <svg className="mx-auto h-12 w-12 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16c-.77.833.192 2.5 1.732 2.5z" />
              </svg>
              <h3 className="mt-2 text-sm font-medium text-gray-900">清理失败</h3>
              <p className="mt-1 text-sm text-gray-500">{error}</p>
            </div>
          ) : progress ? (
            <div className="space-y-4">
              {/* Progress Bar */}
              <div>
                <div className="flex justify-between text-sm text-gray-600 mb-1">
                  <span>进度</span>
                  <span>{Math.round(progress.percent_complete)}%</span>
                </div>
                <div className="w-full bg-gray-200 rounded-full h-2">
                  <div
                    className="bg-blue-600 h-2 rounded-full transition-all duration-300"
                    style={{ width: `${progress.percent_complete}%` }}
                  />
                </div>
              </div>

              {/* Statistics */}
              <div className="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="text-gray-600">已处理:</span>
                  <span className="ml-1 font-medium">{progress.current_step}/{progress.total_steps}</span>
                </div>
                <div>
                  <span className="text-gray-600">已删除:</span>
                  <span className="ml-1 font-medium text-green-600">{progress.files_deleted}</span>
                </div>
                <div>
                  <span className="text-gray-600">失败:</span>
                  <span className="ml-1 font-medium text-red-600">{progress.files_failed}</span>
                </div>
                <div>
                  <span className="text-gray-600">释放空间:</span>
                  <span className="ml-1 font-medium">{formatFileSize(progress.space_freed)}</span>
                </div>
              </div>

              {/* Current File */}
              {progress.current_file && (
                <div className="text-xs text-gray-500">
                  <span>当前文件: </span>
                  <span className="font-mono">{progress.current_file}</span>
                </div>
              )}

              {/* Completion Message */}
              {isComplete && result && (
                <div className="text-center py-2">
                  <svg className="mx-auto h-8 w-8 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                  </svg>
                  <p className="mt-1 text-sm text-green-600 font-medium">清理操作已完成</p>
                  <div className="mt-2 text-xs text-gray-500 space-y-1">
                    <div>删除文件: {result.summary.deleted_files} 个</div>
                    <div>释放空间: {formatFileSize(result.summary.space_freed)}</div>
                    <div>耗时: {formatDuration(result.summary.duration / 1000000000)}</div>
                    {result.performance.files_per_second > 0 && (
                      <div>处理速度: {result.performance.files_per_second.toFixed(1)} 文件/秒</div>
                    )}
                  </div>
                </div>
              )}
            </div>
          ) : (
            <div className="text-center py-4">
              <svg className="animate-spin mx-auto h-8 w-8 text-blue-600" fill="none" viewBox="0 0 24 24">
                <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              <p className="mt-2 text-sm text-gray-600">正在初始化清理操作...</p>
            </div>
          )}
        </div>

        {/* Footer */}
        {isComplete && (
          <div className="px-6 py-4 border-t border-gray-200 flex justify-end">
            <button
              onClick={onComplete}
              className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
            >
              完成
            </button>
          </div>
        )}
      </div>
    </div>
  );
};