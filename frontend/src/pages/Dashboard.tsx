import { useState, useEffect, useCallback } from 'react';
import type {
  BenchmarkTask,
  DiskInfo,
  TestType,
  ProgressPayload,
  StatusPayload,
  TaskStatus,
} from '../types';
import { getDisks, createTask, getTasks, startTask, cancelTask, deleteTask } from '../services/api';
import wsClient from '../services/websocket';
import { CleanupButton } from '../components/Cleanup/CleanupButton';

const TEST_TYPES: { value: TestType; label: string; description: string }[] = [
  { value: 'bandwidth', label: '带宽测试', description: '测量顺序读写带宽 (MB/s)' },
  { value: 'blocksize', label: '块大小探测', description: '找出最优 I/O 块大小' },
  { value: 'iops', label: 'IOPS 测试', description: '测量随机读写 IOPS' },
  { value: 'latency', label: '延迟测试', description: '测量 I/O 延迟分布' },
  { value: 'memory_compare', label: '内存对比', description: '对比磁盘与内存性能' },
  { value: 'full', label: '完整测试', description: '运行所有测试项目' },
];

function Dashboard() {
  const [disks, setDisks] = useState<DiskInfo[]>([]);
  const [tasks, setTasks] = useState<BenchmarkTask[]>([]);
  const [selectedDisk, setSelectedDisk] = useState<string>('');
  const [selectedTestType, setSelectedTestType] = useState<TestType>('bandwidth');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [currentTask, setCurrentTask] = useState<BenchmarkTask | null>(null);
  const [progress, setProgress] = useState<ProgressPayload | null>(null);

  // Load disks and tasks on mount
  useEffect(() => {
    async function loadData() {
      try {
        const [diskList, taskList] = await Promise.all([getDisks(), getTasks()]);
        setDisks(diskList);
        setTasks(taskList.tasks);
        
        // Auto-select /data/workspace if available, otherwise first disk
        if (diskList.length > 0 && !selectedDisk) {
          const defaultDisk = diskList.find(d => d.path === '/data/workspace') || diskList[0];
          setSelectedDisk(defaultDisk.path);
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load data');
      }
    }
    loadData();
  }, []);

  // WebSocket handlers
  const handleProgress = useCallback((payload: ProgressPayload) => {
    setProgress(payload);
  }, []);

  const handleStatus = useCallback((payload: StatusPayload) => {
    setCurrentTask((prev) => {
      if (!prev) return null;
      return { ...prev, status: payload.status };
    });
    
    // Update task in the tasks list as well
    setTasks((prevTasks) => 
      prevTasks.map((task) => 
        task.id === currentTask?.id 
          ? { ...task, status: payload.status }
          : task
      )
    );
    
    if (payload.status === 'completed' || payload.status === 'failed' || payload.status === 'cancelled') {
      // Refresh tasks list to get the complete result
      getTasks().then((res) => setTasks(res.tasks));
    }
  }, [currentTask?.id]);

  // Connect WebSocket when task is running
  useEffect(() => {
    if (currentTask?.status === 'running') {
      wsClient.setHandlers({
        onProgress: handleProgress,
        onStatus: handleStatus,
      });
      wsClient.connect(currentTask.id);
    }

    return () => {
      if (currentTask?.status !== 'running') {
        wsClient.disconnect();
      }
    };
  }, [currentTask?.id, currentTask?.status, handleProgress, handleStatus]);

  const handleStartTest = async () => {
    if (!selectedDisk) {
      setError('请选择目录');
      return;
    }

    setIsLoading(true);
    setError(null);
    setProgress(null);

    try {
      const task = await createTask({
        disk_path: selectedDisk,
        test_type: selectedTestType,
      });
      
      setCurrentTask(task);
      await startTask(task.id);
      
      // Update task status to running and refresh task list
      setCurrentTask((prev) => prev ? { ...prev, status: 'running' } : null);
      
      // Refresh the task list to show the new task
      const taskList = await getTasks();
      setTasks(taskList.tasks);
      
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to start test');
    } finally {
      setIsLoading(false);
    }
  };

  const handleCancelTest = async () => {
    if (!currentTask) return;

    try {
      await cancelTask(currentTask.id);
      setCurrentTask((prev) => prev ? { ...prev, status: 'cancelled' } : null);
      setProgress(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to cancel test');
    }
  };

  const handleDeleteTask = async (taskId: string) => {
    if (!confirm('确定要删除这个任务记录吗？')) {
      return;
    }

    try {
      await deleteTask(taskId);
      
      // Remove task from local state
      setTasks((prevTasks) => prevTasks.filter((task) => task.id !== taskId));
      
      // If the deleted task is the current task, clear it
      if (currentTask?.id === taskId) {
        setCurrentTask(null);
        setProgress(null);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete task');
    }
  };

  const formatBytes = (bytes: number): string => {
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let unitIndex = 0;
    let size = bytes;
    while (size >= 1024 && unitIndex < units.length - 1) {
      size /= 1024;
      unitIndex++;
    }
    return `${size.toFixed(1)} ${units[unitIndex]}`;
  };

  const getStatusBadge = (status: TaskStatus) => {
    const styles: Record<TaskStatus, string> = {
      pending: 'bg-yellow-100 text-yellow-800',
      running: 'bg-blue-100 text-blue-800',
      completed: 'bg-green-100 text-green-800',
      failed: 'bg-red-100 text-red-800',
      cancelled: 'bg-gray-100 text-gray-800',
    };
    const labels: Record<TaskStatus, string> = {
      pending: '等待中',
      running: '运行中',
      completed: '已完成',
      failed: '失败',
      cancelled: '已取消',
    };
    return (
      <span className={`px-2 py-1 text-xs font-medium rounded-full ${styles[status]}`}>
        {labels[status]}
      </span>
    );
  };

  return (
    <div className="space-y-6">
      {/* Error Alert */}
      {error && (
        <div className="bg-red-50 border-l-4 border-red-400 p-4 rounded">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <p className="text-sm text-red-700">{error}</p>
            </div>
            <div className="ml-auto pl-3">
              <button onClick={() => setError(null)} className="text-red-400 hover:text-red-600">
                <svg className="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                  <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
                </svg>
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Test Configuration */}
      <div className="bg-white shadow rounded-lg p-6">
        <h2 className="text-lg font-medium text-gray-900 mb-4">测试配置</h2>
        
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          {/* Disk Selection */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              选择目录
            </label>
            <select
              value={selectedDisk}
              onChange={(e) => setSelectedDisk(e.target.value)}
              disabled={currentTask?.status === 'running'}
              className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 disabled:bg-gray-100"
            >
              {disks.length === 0 ? (
                <option value="">加载中...</option>
              ) : (
                <>
                  <option value="">请选择目录...</option>
                  {disks.map((disk) => (
                    <option key={disk.path} value={disk.path}>
                      {disk.path} - {formatBytes(disk.free_bytes)} 可用
                    </option>
                  ))}
                </>
              )}
            </select>
          </div>

          {/* Test Type Selection */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              测试类型
            </label>
            <select
              value={selectedTestType}
              onChange={(e) => setSelectedTestType(e.target.value as TestType)}
              disabled={currentTask?.status === 'running'}
              className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 disabled:bg-gray-100"
            >
              {TEST_TYPES.map((type) => (
                <option key={type.value} value={type.value}>
                  {type.label} - {type.description}
                </option>
              ))}
            </select>
          </div>
        </div>

        {/* Action Buttons */}
        <div className="mt-6 flex space-x-4">
          {currentTask?.status === 'running' ? (
            <button
              onClick={handleCancelTest}
              className="px-4 py-2 bg-red-600 text-white rounded-md hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-2"
            >
              取消测试
            </button>
          ) : (
            <>
              <button
                onClick={handleStartTest}
                disabled={isLoading || !selectedDisk}
                className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:bg-gray-400 disabled:cursor-not-allowed"
              >
                {isLoading ? '启动中...' : '开始测试'}
              </button>
              
              <CleanupButton
                disabled={currentTask?.status === 'running' as TaskStatus || isLoading}
                onCleanupComplete={() => {
                  // Refresh tasks list after cleanup
                  getTasks().then(taskList => setTasks(taskList.tasks));
                }}
                className="ml-2"
              />
            </>
          )}
        </div>
      </div>

      {/* Progress Section */}
      {currentTask && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">测试进度</h2>
          
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <span className="text-sm text-gray-600">任务 ID: {currentTask.id}</span>
              {getStatusBadge(currentTask.status)}
            </div>

            {progress && (
              <>
                <div className="text-sm text-gray-600">{progress.message}</div>
                <div className="w-full bg-gray-200 rounded-full h-2.5">
                  <div
                    className="bg-blue-600 h-2.5 rounded-full transition-all duration-300"
                    style={{ width: `${progress.percent_complete}%` }}
                  />
                </div>
                <div className="text-sm text-gray-500 text-right">
                  {progress.percent_complete.toFixed(1)}%
                </div>
              </>
            )}

            {currentTask.status === 'completed' && currentTask.result && (
              <div className="mt-4">
                <a
                  href={`/report/${currentTask.id}`}
                  className="inline-flex items-center px-4 py-2 bg-green-600 text-white rounded-md hover:bg-green-700"
                >
                  查看报告
                </a>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Recent Tasks */}
      {tasks.length > 0 && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">历史任务</h2>
          
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    任务 ID
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    测试目录
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    测试类型
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    状态
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    创建时间
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    操作
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {tasks.slice(0, 10).map((task) => (
                  <tr key={task.id}>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-mono text-gray-900">
                      {task.id.slice(0, 8)}...
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {task.target_path || '-'}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {TEST_TYPES.find((t) => t.value === task.type)?.label || task.type}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      {getStatusBadge(task.status)}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {new Date(task.created_at).toLocaleString()}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      <div className="flex space-x-2">
                        {task.status === 'completed' && (
                          <a
                            href={`/report/${task.id}`}
                            className="text-blue-600 hover:text-blue-900"
                          >
                            查看报告
                          </a>
                        )}
                        {(task.status === 'completed' || task.status === 'failed' || task.status === 'cancelled') && (
                          <button
                            onClick={() => handleDeleteTask(task.id)}
                            className="text-red-600 hover:text-red-900 ml-2"
                            title="删除任务"
                          >
                            删除
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}

export default Dashboard;
