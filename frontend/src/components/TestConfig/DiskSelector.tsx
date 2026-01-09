import type { DiskInfo } from '../../types';

interface DiskSelectorProps {
  disks: DiskInfo[];
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
}

function formatBytes(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let unitIndex = 0;
  let size = bytes;
  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }
  return `${size.toFixed(1)} ${units[unitIndex]}`;
}

function DiskSelector({ disks, value, onChange, disabled }: DiskSelectorProps) {
  return (
    <div>
      <label className="block text-sm font-medium text-gray-700 mb-2">
        选择磁盘
      </label>
      
      {disks.length === 0 ? (
        <div className="flex items-center justify-center p-4 bg-gray-50 rounded-lg border border-gray-200">
          <svg className="animate-spin h-5 w-5 text-gray-400 mr-2" fill="none" viewBox="0 0 24 24">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
          </svg>
          <span className="text-gray-500">加载磁盘列表...</span>
        </div>
      ) : (
        <div className="space-y-2">
          {disks.map((disk) => (
            <label
              key={disk.path}
              className={`flex items-center p-4 border rounded-lg cursor-pointer transition-colors ${
                value === disk.path
                  ? 'border-blue-500 bg-blue-50'
                  : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
              } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
            >
              <input
                type="radio"
                name="disk"
                value={disk.path}
                checked={value === disk.path}
                onChange={(e) => onChange(e.target.value)}
                disabled={disabled}
                className="h-4 w-4 text-blue-600 focus:ring-blue-500"
              />
              <div className="ml-3 flex-1">
                <div className="flex items-center justify-between">
                  <span className="font-medium text-gray-900">{disk.path}</span>
                  <span className="text-sm text-gray-500">{disk.filesystem}</span>
                </div>
                <div className="flex items-center justify-between mt-1">
                  <span className="text-sm text-gray-500">
                    设备: {disk.device}
                  </span>
                  <span className="text-sm text-gray-500">
                    可用: {formatBytes(disk.free_bytes)} / {formatBytes(disk.total_bytes)}
                  </span>
                </div>
                <div className="mt-2 w-full bg-gray-200 rounded-full h-1.5">
                  <div
                    className={`h-1.5 rounded-full ${
                      disk.usage_percent > 90
                        ? 'bg-red-500'
                        : disk.usage_percent > 70
                        ? 'bg-yellow-500'
                        : 'bg-green-500'
                    }`}
                    style={{ width: `${disk.usage_percent}%` }}
                  />
                </div>
              </div>
            </label>
          ))}
        </div>
      )}
    </div>
  );
}

export default DiskSelector;
