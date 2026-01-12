// Task status enum
export type TaskStatus = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';

// Test type enum
export type TestType = 'bandwidth' | 'blocksize' | 'iops' | 'latency' | 'memory_compare' | 'full';

// Disk information
export interface DiskInfo {
  path: string;
  device: string;
  mount_point: string;
  filesystem: string;
  total_bytes: number;
  free_bytes: number;
  used_bytes: number;
  usage_percent: number;
  writable: boolean;
}

// Test configuration
export interface TestConfig {
  disk_path: string;
  test_type: TestType;
  file_size: number;
  block_size: number;
  iterations: number;
  queue_depth: number;
}

// System information
export interface SystemInfo {
  hostname: string;
  os: string;
  kernel: string;
  arch: string;
  cpu_model: string;
  cpu_cores: number;
  memory_total_bytes: number;
  disk_info: DiskInfo;
}

// Bandwidth metric
export interface BandwidthMetric {
  bandwidth_mb_s: number;
  block_size: number;
  file_size: number;
  duration: number;
}

// Bandwidth result
export interface BandwidthResult {
  sequential_read: BandwidthMetric;
  sequential_write: BandwidthMetric;
}

// Block size metric
export interface BlockSizeMetric {
  block_size: number;
  read_mb_s: number;
  write_mb_s: number;
  read_bandwidth_mb_s: number;
  write_bandwidth_mb_s: number;
  read_iops: number;
  write_iops: number;
}

// Block size result
export interface BlockSizeResult {
  results: BlockSizeMetric[];
  optimal_block_size: number;
  optimal_read_block: number;
  optimal_write_block: number;
  optimal_read_bandwidth: number;
  optimal_write_bandwidth: number;
}

// IOPS metric
export interface IOPSMetric {
  iops: number;
  block_size: number;
  duration: number;
}

// IOPS result
export interface IOPSResult {
  random_read: IOPSMetric;
  random_write: IOPSMetric;
}

// Latency metric
export interface LatencyMetric {
  min_us: number;
  max_us: number;
  avg_us: number;
  p50_us: number;
  p90_us: number;
  p99_us: number;
  p999_us: number;
}

// Histogram bucket
export interface HistogramBucket {
  range_start_us: number;
  range_end_us: number;
  count: number;
}

// Latency result
export interface LatencyResult {
  read_latency: LatencyMetric;
  write_latency: LatencyMetric;
  histogram: HistogramBucket[];
}

// Memory result
export interface MemoryResult {
  read_mb_s: number;
  write_mb_s: number;
  copy_mb_s: number;
  disk_read_ratio: number;
  disk_write_ratio: number;
}

// Benchmark result
export interface BenchmarkResult {
  task_id: string;
  system_info: SystemInfo;
  generated_at: string;
  bandwidth?: BandwidthResult;
  blocksize?: BlockSizeResult;
  iops?: IOPSResult;
  latency?: LatencyResult;
  memory?: MemoryResult;
  warnings?: string[];
}

// Benchmark task
export interface BenchmarkTask {
  id: string;
  type: TestType;
  target_path: string;
  config: TestConfig;
  status: TaskStatus;
  progress: number;
  error?: string;
  result?: BenchmarkResult;
  created_at: string;
  started_at?: string;
  completed_at?: string;
}

// WebSocket message types
export type WSMessageType = 'progress' | 'metrics' | 'status' | 'error' | 'result' | 'cleanup_progress' | 'cleanup_result' | 'cleanup_error' | 'cleanup_cancelled';

// WebSocket message
export interface WSMessage<T = unknown> {
  type: WSMessageType;
  task_id: string;
  payload: T;
}

// Progress payload
export interface ProgressPayload {
  phase: string;
  current_step: number;
  total_steps: number;
  percent_complete: number;
  message: string;
}

// Metrics payload
export interface MetricsPayload {
  timestamp: string;
  current_bandwidth_mbps?: number;
  current_iops?: number;
  current_latency_us?: number;
  bytes_processed: number;
  elapsed_seconds: number;
}

// Status payload
export interface StatusPayload {
  status: TaskStatus;
  message?: string;
  error_code?: string;
}

// API response wrapper
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
  };
}

// Create task request
export interface CreateTaskRequest {
  disk_path: string;
  test_type: TestType;
  file_size?: number;
  block_size?: number;
  iterations?: number;
}

// List tasks response
export interface ListTasksResponse {
  tasks: BenchmarkTask[];
  total: number;
}
