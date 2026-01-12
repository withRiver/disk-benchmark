// Cleanup API client service

// Internal request function (copied from api.ts pattern)
async function apiRequest<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const url = `/api/v1${endpoint}`;
  const config: RequestInit = {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  };

  const response = await fetch(url, config);
  
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${response.statusText}`);
  }

  return response.json();
}

// Generic API response interface
interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: any;
  };
}

export interface CleanupScanRequest {
  directories?: string[];
  max_age_hours?: number;
  include_locked?: boolean;
}

export interface TestFile {
  path: string;
  name: string;
  size: number;
  mod_time: string;
  created_by: string;
  task_id?: string;
}

export interface CleanupScanResponse {
  success: boolean;
  data: {
    operation_id: string;
    total_files: number;
    total_size: number;
    files: TestFile[];
    directories_scanned: string[];
    scan_duration_ms: number;
  };
}

export interface CleanupExecuteRequest {
  operation_id: string;
  task_id: string;
  confirm: boolean;
  settings?: {
    max_workers?: number;
    progress_interval?: number;
  };
}

export interface CleanupExecuteResponse {
  success: boolean;
  data: {
    operation_id: string;
    task_id: string;
    message: string;
  };
}

export interface CleanupSettings {
  auto_cleanup_enabled: boolean;
  auto_cleanup_delay: number;
  preserve_on_failure: boolean;
  max_file_age: number;
  confirmation_required: boolean;
  max_concurrent_workers: number;
  progress_update_interval: number;
}

export interface CleanupSettingsResponse {
  success: boolean;
  data: CleanupSettings;
}

export interface CleanupStatusResponse {
  success: boolean;
  data: {
    operation_id: string;
    status: string;
    progress: {
      total_files: number;
      processed_files: number;
      deleted_files: number;
      failed_files: number;
      percent_complete: number;
      space_freed: number;
      current_file?: string;
    };
  };
}

export interface CleanupHistoryResponse {
  success: boolean;
  data: {
    operations: CleanupOperationSummary[];
    total_count: number;
    limit: number;
    offset: number;
  };
}

export interface CleanupOperationSummary {
  operation_id: string;
  start_time: string;
  end_time?: string;
  status: string;
  total_files: number;
  deleted_files: number;
  failed_files: number;
  space_freed: number;
  duration_ms: number;
  error_summary?: Record<string, number>;
}

export class CleanupService {
  /**
   * Scan for test files that can be cleaned
   */
  async scanFiles(requestData?: CleanupScanRequest): Promise<CleanupScanResponse> {
    const params = new URLSearchParams();
    
    if (requestData?.directories) {
      requestData.directories.forEach(dir => params.append('directories', dir));
    }
    
    if (requestData?.max_age_hours !== undefined) {
      params.append('max_age_hours', requestData.max_age_hours.toString());
    }
    
    if (requestData?.include_locked !== undefined) {
      params.append('include_locked', requestData.include_locked.toString());
    }

    const queryString = params.toString();
    const url = `/cleanup/scan${queryString ? `?${queryString}` : ''}`;
    
    return apiRequest<CleanupScanResponse>(url);
  }

  /**
   * Execute cleanup operation
   */
  async executeCleanup(requestData: CleanupExecuteRequest): Promise<CleanupExecuteResponse> {
    return apiRequest<CleanupExecuteResponse>('/cleanup/execute', {
      method: 'POST',
      body: JSON.stringify(requestData),
    });
  }

  /**
   * Cancel cleanup operation
   */
  async cancelCleanup(operationId: string): Promise<ApiResponse<{ operation_id: string; message: string }>> {
    return await apiRequest(`/cleanup/cancel/${operationId}`, {
      method: 'POST'
    });
  }

  /**
   * Get cleanup operation status
   */
  async getCleanupStatus(operationId: string): Promise<CleanupStatusResponse> {
    return apiRequest<CleanupStatusResponse>(`/cleanup/status/${operationId}`);
  }

  /**
   * Get cleanup settings
   */
  async getSettings(): Promise<CleanupSettingsResponse> {
    return apiRequest<CleanupSettingsResponse>('/cleanup/settings');
  }

  /**
   * Update cleanup settings
   */
  async updateSettings(settings: CleanupSettings): Promise<CleanupSettingsResponse> {
    return apiRequest<CleanupSettingsResponse>('/cleanup/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    });
  }

  /**
   * Get cleanup operation history
   */
  async getHistory(limit?: number, offset?: number): Promise<CleanupHistoryResponse> {
    const params = new URLSearchParams();
    
    if (limit !== undefined) {
      params.append('limit', limit.toString());
    }
    
    if (offset !== undefined) {
      params.append('offset', offset.toString());
    }

    const queryString = params.toString();
    const url = `/cleanup/history${queryString ? `?${queryString}` : ''}`;
    
    return apiRequest<CleanupHistoryResponse>(url);
  }
}

// Export singleton instance
export const cleanupService = new CleanupService();