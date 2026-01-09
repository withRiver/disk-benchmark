import type { LatencyResult, HistogramBucket } from '../../types';

interface LatencyResultProps {
  result: LatencyResult;
}

function LatencyResultComponent({ result }: LatencyResultProps) {
  const formatLatency = (us: number): string => {
    if (us >= 1000) {
      return `${(us / 1000).toFixed(2)} ms`;
    }
    return `${us.toFixed(2)} μs`;
  };

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-medium text-gray-900">延迟测试结果</h3>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Read Latency */}
        <div className="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
          <h4 className="text-sm font-medium text-gray-600 mb-4">读取延迟</h4>
          
          <div className="grid grid-cols-2 gap-4">
            <div className="text-center p-3 bg-blue-50 rounded-lg">
              <p className="text-xs text-blue-600">平均</p>
              <p className="text-lg font-bold text-blue-700">{formatLatency(result.read_latency.avg_us)}</p>
            </div>
            <div className="text-center p-3 bg-blue-50 rounded-lg">
              <p className="text-xs text-blue-600">P50</p>
              <p className="text-lg font-bold text-blue-700">{formatLatency(result.read_latency.p50_us)}</p>
            </div>
            <div className="text-center p-3 bg-blue-50 rounded-lg">
              <p className="text-xs text-blue-600">P99</p>
              <p className="text-lg font-bold text-blue-700">{formatLatency(result.read_latency.p99_us)}</p>
            </div>
            <div className="text-center p-3 bg-blue-50 rounded-lg">
              <p className="text-xs text-blue-600">P99.9</p>
              <p className="text-lg font-bold text-blue-700">{formatLatency(result.read_latency.p999_us)}</p>
            </div>
          </div>

          <div className="mt-4 text-xs text-gray-500 space-y-1">
            <p>最小: {formatLatency(result.read_latency.min_us)}</p>
            <p>最大: {formatLatency(result.read_latency.max_us)}</p>
          </div>
        </div>

        {/* Write Latency */}
        <div className="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
          <h4 className="text-sm font-medium text-gray-600 mb-4">写入延迟</h4>
          
          <div className="grid grid-cols-2 gap-4">
            <div className="text-center p-3 bg-green-50 rounded-lg">
              <p className="text-xs text-green-600">平均</p>
              <p className="text-lg font-bold text-green-700">{formatLatency(result.write_latency.avg_us)}</p>
            </div>
            <div className="text-center p-3 bg-green-50 rounded-lg">
              <p className="text-xs text-green-600">P50</p>
              <p className="text-lg font-bold text-green-700">{formatLatency(result.write_latency.p50_us)}</p>
            </div>
            <div className="text-center p-3 bg-green-50 rounded-lg">
              <p className="text-xs text-green-600">P99</p>
              <p className="text-lg font-bold text-green-700">{formatLatency(result.write_latency.p99_us)}</p>
            </div>
            <div className="text-center p-3 bg-green-50 rounded-lg">
              <p className="text-xs text-green-600">P99.9</p>
              <p className="text-lg font-bold text-green-700">{formatLatency(result.write_latency.p999_us)}</p>
            </div>
          </div>

          <div className="mt-4 text-xs text-gray-500 space-y-1">
            <p>最小: {formatLatency(result.write_latency.min_us)}</p>
            <p>最大: {formatLatency(result.write_latency.max_us)}</p>
          </div>
        </div>
      </div>

      {/* Histogram */}
      {result.histogram && result.histogram.length > 0 && (
        <div className="bg-gray-50 rounded-lg p-4">
          <h4 className="text-sm font-medium text-gray-700 mb-3">延迟分布</h4>
          <div className="space-y-2">
            {result.histogram.map((bucket: HistogramBucket, idx: number) => {
              const maxCount = Math.max(...result.histogram.map((b: HistogramBucket) => b.count));
              return (
                <div key={idx} className="flex items-center text-xs">
                  <span className="w-24 text-gray-500">
                    {formatLatency(bucket.range_start_us)} - {formatLatency(bucket.range_end_us)}
                  </span>
                  <div className="flex-1 h-4 bg-gray-200 rounded overflow-hidden mx-2">
                    <div
                      className="h-full bg-blue-400 rounded"
                      style={{ width: `${(bucket.count / maxCount) * 100}%` }}
                    />
                  </div>
                  <span className="w-16 text-right text-gray-600">{bucket.count}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
}

export default LatencyResultComponent;
