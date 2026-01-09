import type { TestType } from '../../types';

interface TestTypeSelectorProps {
  value: TestType;
  onChange: (value: TestType) => void;
  disabled?: boolean;
}

const TEST_TYPES: { value: TestType; label: string; description: string; icon: string }[] = [
  {
    value: 'bandwidth',
    label: '带宽测试',
    description: '测量顺序读写带宽 (MB/s)',
    icon: '📊',
  },
  {
    value: 'blocksize',
    label: '块大小探测',
    description: '找出最优 I/O 块大小',
    icon: '🔍',
  },
  {
    value: 'iops',
    label: 'IOPS 测试',
    description: '测量随机读写 IOPS',
    icon: '⚡',
  },
  {
    value: 'latency',
    label: '延迟测试',
    description: '测量 I/O 延迟分布',
    icon: '⏱️',
  },
  {
    value: 'memory_compare',
    label: '内存对比',
    description: '对比磁盘与内存性能',
    icon: '🔄',
  },
  {
    value: 'full',
    label: '完整测试',
    description: '运行所有测试项目',
    icon: '🎯',
  },
];

function TestTypeSelector({ value, onChange, disabled }: TestTypeSelectorProps) {
  return (
    <div>
      <label className="block text-sm font-medium text-gray-700 mb-2">
        测试类型
      </label>
      
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
        {TEST_TYPES.map((type) => (
          <label
            key={type.value}
            className={`flex items-start p-4 border rounded-lg cursor-pointer transition-colors ${
              value === type.value
                ? 'border-blue-500 bg-blue-50'
                : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
            } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            <input
              type="radio"
              name="testType"
              value={type.value}
              checked={value === type.value}
              onChange={(e) => onChange(e.target.value as TestType)}
              disabled={disabled}
              className="h-4 w-4 mt-0.5 text-blue-600 focus:ring-blue-500"
            />
            <div className="ml-3">
              <div className="flex items-center">
                <span className="mr-2">{type.icon}</span>
                <span className="font-medium text-gray-900">{type.label}</span>
              </div>
              <p className="text-sm text-gray-500 mt-1">{type.description}</p>
            </div>
          </label>
        ))}
      </div>
    </div>
  );
}

export default TestTypeSelector;
