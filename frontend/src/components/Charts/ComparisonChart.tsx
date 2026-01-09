import { useEffect, useRef } from 'react';
import * as echarts from 'echarts';

interface ComparisonChartProps {
  diskBandwidth: number;
  memoryBandwidth: number;
}

function ComparisonChart({ diskBandwidth, memoryBandwidth }: ComparisonChartProps) {
  const chartRef = useRef<HTMLDivElement>(null);
  const chartInstance = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;

    chartInstance.current = echarts.init(chartRef.current);

    const option: echarts.EChartsOption = {
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        formatter: (params: any) => {
          const data = params[0];
          return `${data.name}: ${data.value.toFixed(2)} MB/s`;
        },
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: ['磁盘', '内存'],
      },
      yAxis: {
        type: 'value',
        name: 'MB/s',
        nameLocation: 'middle',
        nameGap: 50,
      },
      series: [
        {
          type: 'bar',
          data: [
            {
              value: diskBandwidth,
              itemStyle: {
                color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                  { offset: 0, color: '#667eea' },
                  { offset: 1, color: '#764ba2' },
                ]),
              },
            },
            {
              value: memoryBandwidth,
              itemStyle: {
                color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                  { offset: 0, color: '#11998e' },
                  { offset: 1, color: '#38ef7d' },
                ]),
              },
            },
          ],
          barWidth: '50%',
          label: {
            show: true,
            position: 'top',
            formatter: (params: any) => `${params.value.toFixed(0)} MB/s`,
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
  }, [diskBandwidth, memoryBandwidth]);

  return <div ref={chartRef} className="w-full h-64" />;
}

export default ComparisonChart;
