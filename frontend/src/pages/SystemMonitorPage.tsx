import React, { useEffect, useState } from 'react'
import axios from 'axios'
import * as echarts from 'echarts'

interface SystemMetrics {
  cpu: {
    usage: number
    cores: number
    loadAvg: number
  }
  memory: {
    total: number
    used: number
    free: number
    usage: number
  }
  storage: {
    total: number
    used: number
    free: number
    usage: number
  }
}

const SystemMonitorPage: React.FC = () => {
  const [metrics, setMetrics] = useState<SystemMetrics | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchMetrics = async () => {
    try {
      setLoading(true)
      const response = await axios.get('/api/v1/system/metrics')
      setMetrics(response.data)
      setError(null)
    } catch (err) {
      setError('获取系统指标失败')
      console.error(err)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchMetrics()
    const interval = setInterval(fetchMetrics, 5000) // 每5秒刷新一次
    return () => clearInterval(interval)
  }, [])

  useEffect(() => {
    if (metrics) {
      // 初始化 CPU 使用率图表
      const cpuChart = echarts.init(document.getElementById('cpu-chart'))
      cpuChart.setOption({
        title: {
          text: 'CPU 使用率',
          left: 'center'
        },
        tooltip: {
          trigger: 'item'
        },
        series: [{
          name: 'CPU 使用率',
          type: 'gauge',
          detail: {
            formatter: '{value}%'
          },
          data: [{
            value: metrics.cpu.usage,
            name: '使用率'
          }]
        }]
      })

      // 初始化内存使用图表
      const memoryChart = echarts.init(document.getElementById('memory-chart'))
      memoryChart.setOption({
        title: {
          text: '内存使用',
          left: 'center'
        },
        tooltip: {
          trigger: 'item'
        },
        series: [{
          name: '内存使用',
          type: 'pie',
          radius: '70%',
          data: [
            { value: metrics.memory.used, name: '已使用' },
            { value: metrics.memory.free, name: '可用' }
          ],
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }]
      })

      // 初始化存储使用图表
      const storageChart = echarts.init(document.getElementById('storage-chart'))
      storageChart.setOption({
        title: {
          text: '存储使用',
          left: 'center'
        },
        tooltip: {
          trigger: 'item'
        },
        series: [{
          name: '存储使用',
          type: 'pie',
          radius: '70%',
          data: [
            { value: metrics.storage.used, name: '已使用' },
            { value: metrics.storage.free, name: '可用' }
          ],
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }]
      })

      // 响应式调整
      const resizeHandler = () => {
        cpuChart.resize()
        memoryChart.resize()
        storageChart.resize()
      }

      window.addEventListener('resize', resizeHandler)
      return () => window.removeEventListener('resize', resizeHandler)
    }
  }, [metrics])

  if (loading) {
    return <div className="text-center py-10">加载中...</div>
  }

  if (error) {
    return <div className="text-center py-10 text-red-500">{error}</div>
  }

  if (!metrics) {
    return <div className="text-center py-10">无数据</div>
  }

  return (
    <div>
      <h2 className="text-2xl font-bold mb-6">系统监控</h2>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">CPU 信息</h3>
          <div className="mb-4">
            <span className="font-medium">核心数:</span> {metrics.cpu.cores}
          </div>
          <div className="mb-4">
            <span className="font-medium">负载平均值:</span> {metrics.cpu.loadAvg.toFixed(2)}
          </div>
          <div id="cpu-chart" style={{ height: '200px' }}></div>
        </div>
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">内存信息</h3>
          <div className="mb-4">
            <span className="font-medium">总内存:</span> {(metrics.memory.total / (1024 * 1024 * 1024)).toFixed(2)} GB
          </div>
          <div className="mb-4">
            <span className="font-medium">已使用:</span> {(metrics.memory.used / (1024 * 1024 * 1024)).toFixed(2)} GB
          </div>
          <div className="mb-4">
            <span className="font-medium">使用率:</span> {metrics.memory.usage.toFixed(2)}%
          </div>
          <div id="memory-chart" style={{ height: '200px' }}></div>
        </div>
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">存储信息</h3>
          <div className="mb-4">
            <span className="font-medium">总存储:</span> {(metrics.storage.total / (1024 * 1024 * 1024)).toFixed(2)} GB
          </div>
          <div className="mb-4">
            <span className="font-medium">已使用:</span> {(metrics.storage.used / (1024 * 1024 * 1024)).toFixed(2)} GB
          </div>
          <div className="mb-4">
            <span className="font-medium">使用率:</span> {metrics.storage.usage.toFixed(2)}%
          </div>
          <div id="storage-chart" style={{ height: '200px' }}></div>
        </div>
      </div>
    </div>
  )
}

export default SystemMonitorPage
