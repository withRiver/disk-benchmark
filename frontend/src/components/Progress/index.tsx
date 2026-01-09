import type { BenchmarkTask, ProgressPayload, MetricsPayload } from '../../types';
import ProgressBar from './ProgressBar';
import LiveMetrics from './LiveMetrics';

interface ProgressProps {
  task: BenchmarkTask;
  progress: ProgressPayload | null;
  metrics: MetricsPayload | null;
  onCancel: () => void;
}

function Progress({ task, progress, metrics, onCancel }: ProgressProps) {
  const getStatusColor = () => {
    switch (task.status) {
      case 'running':
        return 'text-blue-600';
      case 'completed':
        return 'text-green-600';
      case 'failed':
        return 'text-red-600';
      case 'cancelled':
        return 'text-gray-600';
      default:
        return 'text-yellow-600';
    }
  };

  const getStatusLabel = () => {
    switch (task.status) {
      case 'pending':
        return '等待中';
      case 'running':
        return '运行中';
      case 'completed':
        return '已完成';
      case 'failed':
        return '失败';
      case 'cancelled':
        return '已取消';
      default:
        return task.status;
    }
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-gray-900">测试进度</h3>
          <p className="text-sm text-gray-500">
            任务 ID: <span className="font-mono">{task.id.slice(0, 8)}...</span>
          </p>
        </div>
        <div className="flex items-center space-x-4">
          <span className={`font-medium ${getStatusColor()}`}>
            {getStatusLabel()}
          </span>
          {task.status === 'running' && (
            <button
              onClick={onCancel}
              className="px-3 py-1.5 text-sm text-red-600 border border-red-300 rounded-md hover:bg-red-50 transition-colors"
            >
              取消测试
            </button>
          )}
        </div>
      </div>

      {/* Progress Bar */}
      {progress && (
        <ProgressBar
          phase={progress.phase}
          percent={progress.percent_complete}
          message={progress.message}
        />
      )}

      {/* Live Metrics */}
      {metrics && task.status === 'running' && (
        <LiveMetrics metrics={metrics} />
      )}

      {/* Error Message */}
      {task.status === 'failed' && task.error && (
        <div className="p-4 bg-red-50 border border-red-200 rounded-lg">
          <div className="flex">
            <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
              <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
            </svg>
            <div className="ml-3">
              <h4 className="text-sm font-medium text-red-800">测试失败</h4>
              <p className="text-sm text-red-700 mt-1">{task.error}</p>
            </div>
          </div>
        </div>
      )}

      {/* Completion Actions */}
      {task.status === 'completed' && (
        <div className="p-4 bg-green-50 border border-green-200 rounded-lg">
          <div className="flex items-center justify-between">
            <div className="flex items-center">
              <svg className="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
              </svg>
              <span className="ml-2 text-sm font-medium text-green-800">测试完成</span>
            </div>
            <a
              href={`/report/${task.id}`}
              className="px-4 py-2 bg-green-600 text-white text-sm font-medium rounded-md hover:bg-green-700 transition-colors"
            >
              查看报告
            </a>
          </div>
        </div>
      )}
    </div>
  );
}

export default Progress;
