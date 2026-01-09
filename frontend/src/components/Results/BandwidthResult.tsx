import type { BandwidthResult } from '../../types';

interface BandwidthResultProps {
  result: BandwidthResult;
}

function BandwidthResultComponent({ result }: BandwidthResultProps) {
  return (
    <div className="space-y-4">
      <h3 className="text-lg font-medium text-gray-900">带宽测试结果</h3>
      
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Sequential Read */}
        <div className="bg-gradient-to-br from-blue-50 to-blue-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-blue-600">顺序读取</span>
            <svg className="h-5 w-5 text-blue-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
            </svg>
          </div>
          <p className="text-4xl font-bold text-blue-700">
            {result.sequential_read.bandwidth_mb_s.toFixed(2)}
            <span className="text-lg font-normal ml-1">MB/s</span>
          </p>
          <div className="mt-3 text-sm text-blue-600 space-y-1">
            <p>块大小: {(result.sequential_read.block_size / 1024).toFixed(0)} KB</p>
            <p>测试时长: {result.sequential_read.duration.toFixed(2)} 秒</p>
          </div>
        </div>

        {/* Sequential Write */}
        <div className="bg-gradient-to-br from-green-50 to-green-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-green-600">顺序写入</span>
            <svg className="h-5 w-5 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
            </svg>
          </div>
          <p className="text-4xl font-bold text-green-700">
            {result.sequential_write.bandwidth_mb_s.toFixed(2)}
            <span className="text-lg font-normal ml-1">MB/s</span>
          </p>
          <div className="mt-3 text-sm text-green-600 space-y-1">
            <p>块大小: {(result.sequential_write.block_size / 1024).toFixed(0)} KB</p>
            <p>测试时长: {result.sequential_write.duration.toFixed(2)} 秒</p>
          </div>
        </div>
      </div>

      {/* Comparison Bar */}
      <div className="bg-gray-50 rounded-lg p-4">
        <div className="flex items-center justify-between mb-2">
          <span className="text-sm text-gray-600">读/写性能对比</span>
          <span className="text-sm text-gray-500">
            {(result.sequential_read.bandwidth_mb_s / result.sequential_write.bandwidth_mb_s).toFixed(2)}x
          </span>
        </div>
        <div className="space-y-2">
          <div className="flex items-center">
            <span className="w-12 text-xs text-gray-500">读取</span>
            <div className="flex-1 h-4 bg-gray-200 rounded-full overflow-hidden">
              <div
                className="h-full bg-blue-500 rounded-full"
                style={{
                  width: `${Math.min(100, (result.sequential_read.bandwidth_mb_s / Math.max(result.sequential_read.bandwidth_mb_s, result.sequential_write.bandwidth_mb_s)) * 100)}%`,
                }}
              />
            </div>
          </div>
          <div className="flex items-center">
            <span className="w-12 text-xs text-gray-500">写入</span>
            <div className="flex-1 h-4 bg-gray-200 rounded-full overflow-hidden">
              <div
                className="h-full bg-green-500 rounded-full"
                style={{
                  width: `${Math.min(100, (result.sequential_write.bandwidth_mb_s / Math.max(result.sequential_read.bandwidth_mb_s, result.sequential_write.bandwidth_mb_s)) * 100)}%`,
                }}
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default BandwidthResultComponent;
