import { useEffect, useRef } from 'react';
import * as echarts from 'echarts';
import type { BlockSizeResult } from '../../types';

interface BlockSizeChartProps {
  result: BlockSizeResult;
}

function BlockSizeChart({ result }: BlockSizeChartProps) {
  const chartRef = useRef<HTMLDivElement>(null);
  const chartInstance = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;

    chartInstance.current = echarts.init(chartRef.current);

    const blockSizes = result.results.map((r) => `${r.block_size / 1024}KB`);
    const readData = result.results.map((r) => r.read_mb_s);
    const writeData = result.results.map((r) => r.write_mb_s);

    const option: echarts.EChartsOption = {
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'cross' },
      },
      legend: {
        data: ['读取带宽', '写入带宽'],
        bottom: 0,
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '15%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: blockSizes,
        name: '块大小',
        nameLocation: 'middle',
        nameGap: 30,
      },
      yAxis: {
        type: 'value',
        name: 'MB/s',
        nameLocation: 'middle',
        nameGap: 50,
      },
      series: [
        {
          name: '读取带宽',
          type: 'line',
          data: readData,
          smooth: true,
          symbol: 'circle',
          symbolSize: 8,
          itemStyle: { color: '#3b82f6' },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: 'rgba(59, 130, 246, 0.3)' },
              { offset: 1, color: 'rgba(59, 130, 246, 0.05)' },
            ]),
          },
          markPoint: {
            data: [
              { type: 'max', name: '最大值' },
            ],
          },
        },
        {
          name: '写入带宽',
          type: 'line',
          data: writeData,
          smooth: true,
          symbol: 'circle',
          symbolSize: 8,
          itemStyle: { color: '#10b981' },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: 'rgba(16, 185, 129, 0.3)' },
              { offset: 1, color: 'rgba(16, 185, 129, 0.05)' },
            ]),
          },
          markPoint: {
            data: [
              { type: 'max', name: '最大值' },
            ],
          },
        },
      ],
    };

    chartInstance.current.setOption(option);

    const handleResize = () => {
      chartInstance.current?.resize();
    };
    window.addEventListener('resize', handleResize);

    return () => {
      window.removeEventListener('resize', handleResize);
      chartInstance.current?.dispose();
    };
  }, [result]);

  return <div ref={chartRef} className="w-full h-80" />;
}

export default BlockSizeChart;
