import type {
  WSMessage,
  ProgressPayload,
  MetricsPayload,
  StatusPayload,
} from '../types';

type MessageHandler<T> = (payload: T) => void;

interface WebSocketHandlers {
  onProgress?: MessageHandler<ProgressPayload>;
  onMetrics?: MessageHandler<MetricsPayload>;
  onStatus?: MessageHandler<StatusPayload>;
  onError?: MessageHandler<StatusPayload>;
  onConnect?: () => void;
  onDisconnect?: () => void;
}

class WebSocketClient {
  private ws: WebSocket | null = null;
  private handlers: WebSocketHandlers = {};
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private taskId: string | null = null;
  private isManualClose = false;

  constructor() {
    this.connect = this.connect.bind(this);
    this.disconnect = this.disconnect.bind(this);
    this.handleMessage = this.handleMessage.bind(this);
  }

  connect(taskId?: string): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      if (taskId && this.taskId !== taskId) {
        this.subscribe(taskId);
      }
      return;
    }

    this.isManualClose = false;
    this.taskId = taskId || null;

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    let url = `${protocol}//${host}/ws`;
    if (taskId) {
      url += `?task_id=${taskId}`;
    }

    try {
      this.ws = new WebSocket(url);
      this.ws.onopen = this.handleOpen.bind(this);
      this.ws.onclose = this.handleClose.bind(this);
      this.ws.onerror = this.handleError.bind(this);
      this.ws.onmessage = this.handleMessage.bind(this);
    } catch (error) {
      console.error('WebSocket connection error:', error);
      this.scheduleReconnect();
    }
  }

  disconnect(): void {
    this.isManualClose = true;
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.taskId = null;
    this.reconnectAttempts = 0;
  }

  subscribe(taskId: string): void {
    this.taskId = taskId;
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ action: 'subscribe', task_id: taskId }));
    }
  }

  setHandlers(handlers: WebSocketHandlers): void {
    this.handlers = { ...this.handlers, ...handlers };
  }

  private handleOpen(): void {
    console.log('WebSocket connected');
    this.reconnectAttempts = 0;
    this.handlers.onConnect?.();
  }

  private handleClose(): void {
    console.log('WebSocket disconnected');
    this.handlers.onDisconnect?.();
    
    if (!this.isManualClose) {
      this.scheduleReconnect();
    }
  }

  private handleError(event: Event): void {
    console.error('WebSocket error:', event);
  }

  private handleMessage(event: MessageEvent): void {
    try {
      // Handle multiple messages in one frame (newline separated)
      const messages = event.data.split('\n').filter(Boolean);
      
      for (const msgStr of messages) {
        const message: WSMessage = JSON.parse(msgStr);
        
        // Filter by task ID if subscribed
        if (this.taskId && message.task_id !== this.taskId) {
          continue;
        }

        switch (message.type) {
          case 'progress':
            this.handlers.onProgress?.(message.payload as ProgressPayload);
            break;
          case 'metrics':
            this.handlers.onMetrics?.(message.payload as MetricsPayload);
            break;
          case 'status':
            this.handlers.onStatus?.(message.payload as StatusPayload);
            break;
          case 'error':
            this.handlers.onError?.(message.payload as StatusPayload);
            break;
          default:
            console.warn('Unknown message type:', message.type);
        }
      }
    } catch (error) {
      console.error('Failed to parse WebSocket message:', error);
    }
  }

  private scheduleReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('Max reconnect attempts reached');
      return;
    }

    this.reconnectAttempts++;
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);
    
    console.log(`Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
    
    setTimeout(() => {
      this.connect(this.taskId || undefined);
    }, delay);
  }

  isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  getTaskId(): string | null {
    return this.taskId;
  }
}

// Singleton instance
export const wsClient = new WebSocketClient();

// React hook for WebSocket
export function useWebSocket(
  _taskId: string | undefined,
  _handlers: WebSocketHandlers
): { isConnected: boolean } {
  // This is a placeholder - will be implemented with React hooks
  // For now, just return connection status
  return { isConnected: wsClient.isConnected() };
}

export default wsClient;
