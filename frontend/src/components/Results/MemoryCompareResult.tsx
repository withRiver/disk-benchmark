import type { MemoryResult } from '../../types';

interface MemoryResultProps {
  result: MemoryResult;
}

function MemoryResultComponent({ result }: MemoryResultProps) {
  const maxBandwidth = Math.max(result.read_mb_s, result.write_mb_s);

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-medium text-gray-900">内存性能测试结果</h3>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {/* Memory Read */}
        <div className="bg-gradient-to-br from-blue-50 to-blue-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-blue-600">内存读取</span>
            <svg className="h-5 w-5 text-blue-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
            </svg>
          </div>
          <p className="text-3xl font-bold text-blue-700">
            {result.read_mb_s.toFixed(2)}
            <span className="text-sm font-normal ml-1">MB/s</span>
          </p>
        </div>

        {/* Memory Write */}
        <div className="bg-gradient-to-br from-green-50 to-green-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-green-600">内存写入</span>
            <svg className="h-5 w-5 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
            </svg>
          </div>
          <p className="text-3xl font-bold text-green-700">
            {result.write_mb_s.toFixed(2)}
            <span className="text-sm font-normal ml-1">MB/s</span>
          </p>
        </div>

        {/* Disk Read Ratio */}
        <div className="bg-gradient-to-br from-yellow-50 to-yellow-100 rounded-xl p-6 shadow-sm">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm font-medium text-yellow-600">磁盘/内存读取比</span>
            <svg className="h-5 w-5 text-yellow-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
            </svg>
          </div>
          <p className="text-3xl font-bold text-yellow-700">
            {result.disk_read_ratio.toFixed(2)}
            <span className="text-sm font-normal ml-1">x</span>
          </p>
          <p className="text-xs text-yellow-600 mt-1">内存比磁盘快</p>
        </div>
      </div>

      {/* Visual Comparison */}
      <div className="bg-gray-50 rounded-lg p-6">
        <h4 className="text-sm font-medium text-gray-700 mb-4">内存带宽对比</h4>
        
        <div className="space-y-4">
          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="text-sm text-gray-600">读取</span>
              <span className="text-sm font-medium text-gray-900">
                {result.read_mb_s.toFixed(2)} MB/s
              </span>
            </div>
            <div className="h-8 bg-gray-200 rounded-lg overflow-hidden">
              <div
                className="h-full bg-gradient-to-r from-blue-400 to-blue-500 rounded-lg transition-all"
                style={{ width: `${(result.read_mb_s / maxBandwidth) * 100}%` }}
              />
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="text-sm text-gray-600">写入</span>
              <span className="text-sm font-medium text-gray-900">
                {result.write_mb_s.toFixed(2)} MB/s
              </span>
            </div>
            <div className="h-8 bg-gray-200 rounded-lg overflow-hidden">
              <div
                className="h-full bg-gradient-to-r from-green-400 to-green-500 rounded-lg transition-all"
                style={{ width: `${(result.write_mb_s / maxBandwidth) * 100}%` }}
              />
            </div>
          </div>
        </div>

        {result.copy_mb_s > 0 && (
          <div className="mt-4 p-3 bg-purple-50 border border-purple-200 rounded-lg">
            <p className="text-sm text-purple-800">
              <strong>内存拷贝带宽：</strong>{result.copy_mb_s.toFixed(2)} MB/s
            </p>
          </div>
        )}
      </div>
    </div>
  );
}

export default MemoryResultComponent;
