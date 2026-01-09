import type { MetricsPayload } from '../../types';

interface LiveMetricsProps {
  metrics: MetricsPayload;
}

function formatBytes(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB'];
  let unitIndex = 0;
  let size = bytes;
  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }
  return `${size.toFixed(2)} ${units[unitIndex]}`;
}

function formatDuration(seconds: number): string {
  if (seconds < 60) {
    return `${seconds.toFixed(1)}s`;
  }
  const minutes = Math.floor(seconds / 60);
  const secs = seconds % 60;
  return `${minutes}m ${secs.toFixed(0)}s`;
}

function LiveMetrics({ metrics }: LiveMetricsProps) {
  return (
    <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
      {/* Bandwidth */}
      {metrics.current_bandwidth_mbps !== undefined && (
        <div className="bg-blue-50 rounded-lg p-4">
          <div className="text-sm text-blue-600 font-medium">当前带宽</div>
          <div className="text-2xl font-bold text-blue-700 mt-1">
            {metrics.current_bandwidth_mbps.toFixed(1)}
            <span className="text-sm font-normal ml-1">MB/s</span>
          </div>
        </div>
      )}

      {/* IOPS */}
      {metrics.current_iops !== undefined && (
        <div className="bg-purple-50 rounded-lg p-4">
          <div className="text-sm text-purple-600 font-medium">当前 IOPS</div>
          <div className="text-2xl font-bold text-purple-700 mt-1">
            {metrics.current_iops.toFixed(0)}
            <span className="text-sm font-normal ml-1">IOPS</span>
          </div>
        </div>
      )}

      {/* Latency */}
      {metrics.current_latency_us !== undefined && (
        <div className="bg-orange-50 rounded-lg p-4">
          <div className="text-sm text-orange-600 font-medium">当前延迟</div>
          <div className="text-2xl font-bold text-orange-700 mt-1">
            {metrics.current_latency_us.toFixed(1)}
            <span className="text-sm font-normal ml-1">μs</span>
          </div>
        </div>
      )}

      {/* Bytes Processed */}
      <div className="bg-green-50 rounded-lg p-4">
        <div className="text-sm text-green-600 font-medium">已处理数据</div>
        <div className="text-2xl font-bold text-green-700 mt-1">
          {formatBytes(metrics.bytes_processed)}
        </div>
      </div>

      {/* Elapsed Time */}
      <div className="bg-gray-50 rounded-lg p-4">
        <div className="text-sm text-gray-600 font-medium">已用时间</div>
        <div className="text-2xl font-bold text-gray-700 mt-1">
          {formatDuration(metrics.elapsed_seconds)}
        </div>
      </div>
    </div>
  );
}

export default LiveMetrics;
