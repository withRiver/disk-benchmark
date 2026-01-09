import { useEffect, useRef } from 'react';
import * as echarts from 'echarts';
import type { HistogramBucket } from '../../types';

interface LatencyHistogramProps {
  histogram: HistogramBucket[];
  title?: string;
}

function formatLatency(us: number): string {
  if (us >= 1000) {
    return `${(us / 1000).toFixed(0)}ms`;
  }
  return `${us.toFixed(0)}μs`;
}

function LatencyHistogram({ histogram, title = '延迟分布' }: LatencyHistogramProps) {
  const chartRef = useRef<HTMLDivElement>(null);
  const chartInstance = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    if (!chartRef.current || !histogram.length) return;

    chartInstance.current = echarts.init(chartRef.current);

    const labels = histogram.map(
      (b) => `${formatLatency(b.range_start_us)}-${formatLatency(b.range_end_us)}`
    );
    const data = histogram.map((b) => b.count);

    const option: echarts.EChartsOption = {
      title: {
        text: title,
        left: 'center',
        textStyle: { fontSize: 14, fontWeight: 'normal' },
      },
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        formatter: (params: any) => {
          const data = params[0];
          return `${data.name}<br/>样本数: ${data.value}`;
        },
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '15%',
        top: '15%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: labels,
        axisLabel: {
          rotate: 45,
          fontSize: 10,
        },
      },
      yAxis: {
        type: 'value',
        name: '样本数',
        nameLocation: 'middle',
        nameGap: 40,
      },
      series: [
        {
          type: 'bar',
          data: data.map((value, index) => ({
            value,
            itemStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: index < data.length / 2 ? '#4ade80' : '#f97316' },
                { offset: 1, color: index < data.length / 2 ? '#22c55e' : '#ea580c' },
              ]),
            },
          })),
          barWidth: '70%',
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
  }, [histogram, title]);

  if (!histogram.length) {
    return (
      <div className="flex items-center justify-center h-64 bg-gray-50 rounded-lg">
        <p className="text-gray-500">无直方图数据</p>
      </div>
    );
  }

  return <div ref={chartRef} className="w-full h-64" />;
}

export default LatencyHistogram;
