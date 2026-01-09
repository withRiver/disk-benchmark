import type {
  ApiResponse,
  BenchmarkTask,
  CreateTaskRequest,
  DiskInfo,
  ListTasksResponse,
  SystemInfo,
} from '../types';

const API_BASE = '/api/v1';

class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public status?: number
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

async function request<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const url = `${API_BASE}${endpoint}`;
  const config: RequestInit = {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  };

  const response = await fetch(url, config);
  const data: ApiResponse<T> = await response.json();

  if (!response.ok || !data.success) {
    throw new ApiError(
      data.error?.code || 'UNKNOWN_ERROR',
      data.error?.message || 'An unknown error occurred',
      response.status
    );
  }

  return data.data as T;
}

// Disk endpoints
export async function getDisks(): Promise<DiskInfo[]> {
  return request<DiskInfo[]>('/disks');
}

// System endpoints
export async function getSystemInfo(): Promise<SystemInfo> {
  return request<SystemInfo>('/system/info');
}

export async function clearCache(): Promise<void> {
  return request<void>('/system/cache', { method: 'POST' });
}

// Task endpoints
export async function createTask(req: CreateTaskRequest): Promise<BenchmarkTask> {
  return request<BenchmarkTask>('/tasks', {
    method: 'POST',
    body: JSON.stringify(req),
  });
}

export async function getTasks(): Promise<ListTasksResponse> {
  return request<ListTasksResponse>('/tasks');
}

export async function getTask(taskId: string): Promise<BenchmarkTask> {
  return request<BenchmarkTask>(`/tasks/${taskId}`);
}

export async function cancelTask(taskId: string): Promise<void> {
  return request<void>(`/tasks/${taskId}/cancel`, { method: 'POST' });
}

export async function deleteTask(taskId: string): Promise<void> {
  return request<void>(`/tasks/${taskId}`, { method: 'DELETE' });
}

export async function startTask(taskId: string): Promise<void> {
  return request<void>(`/tasks/${taskId}/start`, { method: 'POST' });
}

// Export ApiError for error handling
export { ApiError };
