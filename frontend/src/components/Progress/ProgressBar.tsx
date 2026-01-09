interface ProgressBarProps {
  phase: string;
  percent: number;
  message?: string;
}

function ProgressBar({ phase, percent, message }: ProgressBarProps) {
  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-sm">
        <span className="font-medium text-gray-700">{phase}</span>
        <span className="text-gray-500">{percent.toFixed(1)}%</span>
      </div>
      
      <div className="w-full bg-gray-200 rounded-full h-3 overflow-hidden">
        <div
          className="h-full bg-gradient-to-r from-blue-500 to-blue-600 rounded-full transition-all duration-300 ease-out"
          style={{ width: `${Math.min(100, Math.max(0, percent))}%` }}
        >
          {percent > 10 && (
            <div className="h-full w-full bg-gradient-to-r from-transparent via-white/20 to-transparent animate-shimmer" />
          )}
        </div>
      </div>

      {message && (
        <p className="text-sm text-gray-500">{message}</p>
      )}
    </div>
  );
}

export default ProgressBar;
