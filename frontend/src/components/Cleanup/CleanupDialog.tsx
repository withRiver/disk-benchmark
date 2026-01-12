import React from 'react';
import { CleanupScanResponse } from '../../services/cleanup';

interface CleanupDialogProps {
  scanResult: CleanupScanResponse;
  onConfirm: () => void;
  onCancel: () => void;
}

export const CleanupDialog: React.FC<CleanupDialogProps> = ({
  scanResult,
  onConfirm,
  onCancel
}) => {
  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const { data } = scanResult;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl max-w-2xl w-full mx-4 max-h-[80vh] overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-xl font-semibold text-gray-900">
            确认清理操作
          </h2>
          <p className="text-sm text-gray-600 mt-1">
            以下文件将被永久删除，此操作无法撤销
          </p>
        </div>

        {/* Content */}
        <div className="px-6 py-4 overflow-y-auto max-h-96">
          {/* Summary */}
          <div className="mb-4 p-4 bg-yellow-50 border border-yellow-200 rounded-md">
            <div className="flex items-center">
              <svg className="h-5 w-5 text-yellow-400 mr-2" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
              </svg>
              <div>
                <h3 className="text-sm font-medium text-yellow-800">
                  将删除 {data.total_files} 个文件
                </h3>
                <p className="text-sm text-yellow-700">
                  总大小: {formatFileSize(data.total_size)}
                </p>
              </div>
            </div>
          </div>

          {/* Directories */}
          <div className="mb-4">
            <h4 className="text-sm font-medium text-gray-900 mb-2">扫描目录:</h4>
            <ul className="text-sm text-gray-600">
              {data.directories_scanned.map((dir, index) => (
                <li key={index} className="flex items-center">
                  <svg className="h-4 w-4 text-gray-400 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-5l-2-2H5a2 2 0 00-2 2z" />
                  </svg>
                  {dir}
                </li>
              ))}
            </ul>
          </div>

          {/* File List Preview */}
          {data.files.length > 0 && (
            <div className="mb-4">
              <h4 className="text-sm font-medium text-gray-900 mb-2">
                文件预览 {data.files.length > 5 && `(显示前5个，共${data.files.length}个)`}:
              </h4>
              <div className="bg-gray-50 rounded-md p-3 max-h-32 overflow-y-auto">
                {data.files.slice(0, 5).map((file, index) => (
                  <div key={index} className="flex justify-between items-center py-1 text-xs">
                    <span className="text-gray-700 truncate flex-1 mr-2" title={file.path}>
                      {file.name}
                    </span>
                    <span className="text-gray-500 whitespace-nowrap">
                      {formatFileSize(file.size)}
                    </span>
                  </div>
                ))}
                {data.files.length > 5 && (
                  <div className="text-xs text-gray-500 text-center py-1 border-t border-gray-200 mt-1">
                    ... 还有 {data.files.length - 5} 个文件
                  </div>
                )}
              </div>
            </div>
          )}

          {/* No Files Found */}
          {data.files.length === 0 && (
            <div className="text-center py-8">
              <svg className="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <h3 className="mt-2 text-sm font-medium text-gray-900">没有找到测试文件</h3>
              <p className="mt-1 text-sm text-gray-500">
                所有测试文件已经被清理或不存在
              </p>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="px-6 py-4 border-t border-gray-200 flex justify-end space-x-3">
          <button
            onClick={onCancel}
            className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            取消
          </button>
          <button
            onClick={onConfirm}
            disabled={data.files.length === 0}
            className={`px-4 py-2 text-sm font-medium rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 ${
              data.files.length === 0
                ? 'bg-gray-300 text-gray-500 cursor-not-allowed'
                : 'bg-red-600 text-white hover:bg-red-700'
            }`}
          >
            确认删除
          </button>
        </div>
      </div>
    </div>
  );
};