import type { IOPSResult } from '../../types';

interface IOPSResultProps {
  result: IOPSResult;
}

function IOPSResultComponent({ result }: IOPSResultProps) {
  const maxIOPS = Math.max(result.random_read.iops, result.random_write.iops);

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-medium text-gray-900">IOPS 测试结果</h3>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Random Read */}
        <div className="bg-gradient-to-br from-purple-50 to-purple-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-purple-600">随机读取</span>
            <svg className="h-5 w-5 text-purple-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </div>
          <p className="text-4xl font-bold text-purple-700">
            {result.random_read.iops.toLocaleString(undefined, { maximumFractionDigits: 0 })}
            <span className="text-lg font-normal ml-1">IOPS</span>
          </p>
          <div className="mt-3 text-sm text-purple-600 space-y-1">
            <p>块大小: {(result.random_read.block_size / 1024).toFixed(0)} KB</p>
            <p>测试时长: {result.random_read.duration.toFixed(2)} 秒</p>
          </div>
        </div>

        {/* Random Write */}
        <div className="bg-gradient-to-br from-orange-50 to-orange-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-orange-600">随机写入</span>
            <svg className="h-5 w-5 text-orange-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </div>
          <p className="text-4xl font-bold text-orange-700">
            {result.random_write.iops.toLocaleString(undefined, { maximumFractionDigits: 0 })}
            <span className="text-lg font-normal ml-1">IOPS</span>
          </p>
          <div className="mt-3 text-sm text-orange-600 space-y-1">
            <p>块大小: {(result.random_write.block_size / 1024).toFixed(0)} KB</p>
            <p>测试时长: {result.random_write.duration.toFixed(2)} 秒</p>
          </div>
        </div>
      </div>

      {/* Comparison */}
      <div className="bg-gray-50 rounded-lg p-4">
        <div className="flex items-center justify-between mb-2">
          <span className="text-sm text-gray-600">读/写 IOPS 对比</span>
          <span className="text-sm text-gray-500">
            {(result.random_read.iops / result.random_write.iops).toFixed(2)}x
          </span>
        </div>
        <div className="space-y-2">
          <div className="flex items-center">
            <span className="w-12 text-xs text-gray-500">读取</span>
            <div className="flex-1 h-4 bg-gray-200 rounded-full overflow-hidden">
              <div
                className="h-full bg-purple-500 rounded-full transition-all"
                style={{ width: `${(result.random_read.iops / maxIOPS) * 100}%` }}
              />
            </div>
          </div>
          <div className="flex items-center">
            <span className="w-12 text-xs text-gray-500">写入</span>
            <div className="flex-1 h-4 bg-gray-200 rounded-full overflow-hidden">
              <div
                className="h-full bg-orange-500 rounded-full transition-all"
                style={{ width: `${(result.random_write.iops / maxIOPS) * 100}%` }}
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default IOPSResultComponent;
