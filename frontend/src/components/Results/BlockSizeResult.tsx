import type { BlockSizeResult } from '../../types';

interface BlockSizeResultProps {
  result: BlockSizeResult;
}

function BlockSizeResultComponent({ result }: BlockSizeResultProps) {
  const maxBandwidth = Math.max(
    ...result.results.map((r) => Math.max(r.read_mb_s, r.write_mb_s))
  );

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-medium text-gray-900">块大小探测结果</h3>

      {/* Optimal Block Size */}
      <div className="bg-gradient-to-r from-purple-50 to-indigo-50 rounded-xl p-6 shadow-sm">
        <div className="flex items-center justify-between">
          <div>
            <span className="text-sm font-medium text-purple-600">最优块大小</span>
            <p className="text-3xl font-bold text-purple-700 mt-1">
              {(result.optimal_block_size / 1024).toFixed(0)} KB
            </p>
          </div>
          <div className="text-right">
            <p className="text-sm text-purple-600">
              读取: {result.optimal_read_bandwidth.toFixed(2)} MB/s
            </p>
            <p className="text-sm text-purple-600">
              写入: {result.optimal_write_bandwidth.toFixed(2)} MB/s
            </p>
          </div>
        </div>
      </div>

      {/* Results Table */}
      <div className="overflow-x-auto">
        <table className="min-w-full divide-y divide-gray-200">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                块大小
              </th>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                读取带宽
              </th>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                写入带宽
              </th>
              <th className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">
                性能
              </th>
            </tr>
          </thead>
          <tbody className="bg-white divide-y divide-gray-200">
            {result.results.map((item) => {
              const isOptimal = item.block_size === result.optimal_block_size;
              return (
                <tr
                  key={item.block_size}
                  className={isOptimal ? 'bg-purple-50' : ''}
                >
                  <td className="px-4 py-3 whitespace-nowrap">
                    <span className={`text-sm font-medium ${isOptimal ? 'text-purple-700' : 'text-gray-900'}`}>
                      {(item.block_size / 1024).toFixed(0)} KB
                      {isOptimal && (
                        <span className="ml-2 px-2 py-0.5 text-xs bg-purple-200 text-purple-800 rounded-full">
                          最优
                        </span>
                      )}
                    </span>
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {item.read_mb_s.toFixed(2)} MB/s
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {item.write_mb_s.toFixed(2)} MB/s
                  </td>
                  <td className="px-4 py-3 whitespace-nowrap">
                    <div className="flex space-x-1">
                      <div
                        className="h-2 bg-blue-400 rounded"
                        style={{
                          width: `${(item.read_mb_s / maxBandwidth) * 50}px`,
                        }}
                      />
                      <div
                        className="h-2 bg-green-400 rounded"
                        style={{
                          width: `${(item.write_mb_s / maxBandwidth) * 50}px`,
                        }}
                      />
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default BlockSizeResultComponent;
