import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import type { BenchmarkTask } from '../types';
import { getTask } from '../services/api';

function Report() {
  const { taskId } = useParams<{ taskId: string }>();
  const [task, setTask] = useState<BenchmarkTask | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function loadTask() {
      if (!taskId) return;
      
      try {
        const taskData = await getTask(taskId);
        setTask(taskData);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load task');
      } finally {
        setIsLoading(false);
      }
    }
    loadTask();
  }, [taskId]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-red-50 border-l-4 border-red-400 p-4 rounded">
        <p className="text-red-700">{error}</p>
        <Link to="/" className="mt-4 inline-block text-blue-600 hover:text-blue-800">
          返回仪表盘
        </Link>
      </div>
    );
  }

  if (!task) {
    return (
      <div className="text-center py-12">
        <p className="text-gray-500">任务未找到</p>
        <Link to="/" className="mt-4 inline-block text-blue-600 hover:text-blue-800">
          返回仪表盘
        </Link>
      </div>
    );
  }

  const result = task.result;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">测试报告</h1>
          <p className="text-sm text-gray-500 mt-1">任务 ID: {task.id}</p>
          <p className="text-sm text-gray-500">测试目录: {task.target_path}</p>
        </div>
        <Link
          to="/"
          className="px-4 py-2 text-gray-600 hover:text-gray-900"
        >
          返回仪表盘
        </Link>
      </div>

      {/* System Info */}
      {result?.system_info && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">系统信息</h2>
          <dl className="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div>
              <dt className="text-sm text-gray-500">主机名</dt>
              <dd className="text-sm font-medium text-gray-900">{result.system_info.hostname}</dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">操作系统</dt>
              <dd className="text-sm font-medium text-gray-900">{result.system_info.os}</dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">内核版本</dt>
              <dd className="text-sm font-medium text-gray-900">{result.system_info.kernel}</dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">CPU</dt>
              <dd className="text-sm font-medium text-gray-900">{result.system_info.cpu_model}</dd>
            </div>
          </dl>
        </div>
      )}

      {/* Warnings */}
      {result?.warnings && result.warnings.length > 0 && (
        <div className="bg-amber-50 border-l-4 border-amber-400 p-4 rounded">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-amber-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <h3 className="text-sm font-medium text-amber-800">测试警告</h3>
              <ul className="mt-1 text-sm text-amber-700 list-disc list-inside">
                {result.warnings.map((warning, index) => (
                  <li key={index}>{warning}</li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      )}

      {/* Error Message */}
      {task.error && (
        <div className="bg-red-50 border-l-4 border-red-400 p-4 rounded">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <h3 className="text-sm font-medium text-red-800">测试失败</h3>
              <p className="mt-1 text-sm text-red-700">{task.error}</p>
            </div>
          </div>
        </div>
      )}

      {/* No Results Message */}
      {!task.error && !result?.bandwidth && !result?.blocksize && !result?.iops && !result?.latency && !result?.memory && (
        <div className="bg-yellow-50 border-l-4 border-yellow-400 p-4 rounded">
          <div className="flex">
            <div className="flex-shrink-0">
              <svg className="h-5 w-5 text-yellow-400" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
              </svg>
            </div>
            <div className="ml-3">
              <h3 className="text-sm font-medium text-yellow-800">暂无测试结果</h3>
              <p className="mt-1 text-sm text-yellow-700">测试可能正在进行中或尚未产生结果数据。</p>
            </div>
          </div>
        </div>
      )}

      {/* Bandwidth Results */}
      {result?.bandwidth && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">带宽测试结果</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="bg-blue-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-blue-800">顺序读取</h3>
              <p className="text-3xl font-bold text-blue-600 mt-2">
                {result.bandwidth.sequential_read.bandwidth_mb_s.toFixed(2)} MB/s
              </p>
            </div>
            <div className="bg-green-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-green-800">顺序写入</h3>
              <p className="text-3xl font-bold text-green-600 mt-2">
                {result.bandwidth.sequential_write.bandwidth_mb_s.toFixed(2)} MB/s
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Block Size Results */}
      {result?.blocksize && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">块大小探测结果</h2>
          <div className="mb-4">
            <p className="text-sm text-gray-600">
              最优块大小: <span className="font-bold text-blue-600">{result.blocksize.optimal_block_size / 1024} KB</span>
            </p>
          </div>
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500">块大小</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500">读取带宽</th>
                  <th className="px-4 py-2 text-left text-xs font-medium text-gray-500">写入带宽</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {result.blocksize.results.map((item) => (
                  <tr key={item.block_size}>
                    <td className="px-4 py-2 text-sm text-gray-900">{item.block_size / 1024} KB</td>
                    <td className="px-4 py-2 text-sm text-gray-900">{item.read_mb_s.toFixed(2)} MB/s</td>
                    <td className="px-4 py-2 text-sm text-gray-900">{item.write_mb_s.toFixed(2)} MB/s</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* IOPS Results */}
      {result?.iops && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">IOPS 测试结果</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="bg-purple-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-purple-800">随机读取</h3>
              <p className="text-3xl font-bold text-purple-600 mt-2">
                {result.iops.random_read.iops.toFixed(0)} IOPS
              </p>
            </div>
            <div className="bg-orange-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-orange-800">随机写入</h3>
              <p className="text-3xl font-bold text-orange-600 mt-2">
                {result.iops.random_write.iops.toFixed(0)} IOPS
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Latency Results */}
      {result?.latency && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">延迟测试结果</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <h3 className="text-sm font-medium text-gray-700 mb-2">读取延迟</h3>
              <dl className="space-y-1 text-sm">
                <div className="flex justify-between">
                  <dt className="text-gray-500">平均</dt>
                  <dd className="font-medium">{result.latency.read_latency.avg_us.toFixed(2)} μs</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-gray-500">P50</dt>
                  <dd className="font-medium">{result.latency.read_latency.p50_us.toFixed(2)} μs</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-gray-500">P99</dt>
                  <dd className="font-medium">{result.latency.read_latency.p99_us.toFixed(2)} μs</dd>
                </div>
              </dl>
            </div>
            <div>
              <h3 className="text-sm font-medium text-gray-700 mb-2">写入延迟</h3>
              <dl className="space-y-1 text-sm">
                <div className="flex justify-between">
                  <dt className="text-gray-500">平均</dt>
                  <dd className="font-medium">{result.latency.write_latency.avg_us.toFixed(2)} μs</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-gray-500">P50</dt>
                  <dd className="font-medium">{result.latency.write_latency.p50_us.toFixed(2)} μs</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-gray-500">P99</dt>
                  <dd className="font-medium">{result.latency.write_latency.p99_us.toFixed(2)} μs</dd>
                </div>
              </dl>
            </div>
          </div>
        </div>
      )}

      {/* Memory Results */}
      {result?.memory && (
        <div className="bg-white shadow rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-900 mb-4">内存对比结果</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="bg-blue-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-blue-800">内存读取带宽</h3>
              <p className="text-2xl font-bold text-blue-600 mt-2">
                {result.memory.read_mb_s.toFixed(2)} MB/s
              </p>
            </div>
            <div className="bg-green-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-green-800">内存写入带宽</h3>
              <p className="text-2xl font-bold text-green-600 mt-2">
                {result.memory.write_mb_s.toFixed(2)} MB/s
              </p>
            </div>
            <div className="bg-yellow-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-yellow-800">磁盘/内存读取比值</h3>
              <p className="text-2xl font-bold text-yellow-600 mt-2">
                {result.memory.disk_read_ratio.toFixed(2)}x
              </p>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Report;
