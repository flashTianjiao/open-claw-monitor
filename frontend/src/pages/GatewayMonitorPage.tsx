import React, { useEffect, useState } from 'react'
import axios from 'axios'
import * as echarts from 'echarts'

interface GatewayMetrics {
  totalRequests: number
  successRate: number
  averageLatency: number
  agents: Array<{
    name: string
    requests: number
    successRate: number
    averageLatency: number
  }>
  riskHits: number
}

interface GatewayRequest {
  id: string
  agent: string
  model: string
  promptTokens: number
  completionTokens: number
  totalTokens: number
  latency: number
  status: string
  timestamp: string
}

const GatewayMonitorPage: React.FC = () => {
  const [metrics, setMetrics] = useState<GatewayMetrics | null>(null)
  const [requests, setRequests] = useState<GatewayRequest[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchMetrics = async () => {
    try {
      setLoading(true)
      const [metricsResponse, requestsResponse] = await Promise.all([
        axios.get('/api/v1/gateway/metrics'),
        axios.get('/api/v1/gateway/requests')
      ])
      setMetrics(metricsResponse.data)
      setRequests(requestsResponse.data)
      setError(null)
    } catch (err) {
      setError('获取 Gateway 指标失败')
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
      // 初始化请求统计图表
      const requestChart = echarts.init(document.getElementById('request-chart'))
      requestChart.setOption({
        title: {
          text: '请求统计',
          left: 'center'
        },
        tooltip: {
          trigger: 'axis',
          axisPointer: {
            type: 'shadow'
          }
        },
        xAxis: {
          type: 'category',
          data: metrics.agents.map(agent => agent.name)
        },
        yAxis: {
          type: 'value'
        },
        series: [{
          data: metrics.agents.map(agent => agent.requests),
          type: 'bar'
        }]
      })

      // 初始化成功率图表
      const successRateChart = echarts.init(document.getElementById('success-rate-chart'))
      successRateChart.setOption({
        title: {
          text: '成功率',
          left: 'center'
        },
        tooltip: {
          trigger: 'axis',
          axisPointer: {
            type: 'shadow'
          }
        },
        xAxis: {
          type: 'category',
          data: metrics.agents.map(agent => agent.name)
        },
        yAxis: {
          type: 'value',
          axisLabel: {
            formatter: '{value}%'
          }
        },
        series: [{
          data: metrics.agents.map(agent => agent.successRate),
          type: 'bar'
        }]
      })

      // 响应式调整
      const resizeHandler = () => {
        requestChart.resize()
        successRateChart.resize()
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
      <h2 className="text-2xl font-bold mb-6">Gateway 监控</h2>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">总览</h3>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <div className="text-sm text-gray-500">总请求数</div>
              <div className="text-2xl font-bold">{metrics.totalRequests}</div>
            </div>
            <div>
              <div className="text-sm text-gray-500">成功率</div>
              <div className="text-2xl font-bold">{metrics.successRate.toFixed(2)}%</div>
            </div>
            <div>
              <div className="text-sm text-gray-500">平均延迟</div>
              <div className="text-2xl font-bold">{metrics.averageLatency.toFixed(2)}ms</div>
            </div>
            <div>
              <div className="text-sm text-gray-500">风险命中</div>
              <div className="text-2xl font-bold">{metrics.riskHits}</div>
            </div>
          </div>
        </div>
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">Agent 状态</h3>
          <div className="overflow-x-auto">
            <table className="min-w-full">
              <thead>
                <tr>
                  <th className="px-4 py-2">Agent</th>
                  <th className="px-4 py-2">请求数</th>
                  <th className="px-4 py-2">成功率</th>
                  <th className="px-4 py-2">平均延迟</th>
                </tr>
              </thead>
              <tbody>
                {metrics.agents.map((agent, index) => (
                  <tr key={index} className={index % 2 === 0 ? 'bg-gray-50' : 'bg-white'}>
                    <td className="px-4 py-2">{agent.name}</td>
                    <td className="px-4 py-2">{agent.requests}</td>
                    <td className="px-4 py-2">{agent.successRate.toFixed(2)}%</td>
                    <td className="px-4 py-2">{agent.averageLatency.toFixed(2)}ms</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">请求统计</h3>
          <div id="request-chart" style={{ height: '300px' }}></div>
        </div>
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">成功率</h3>
          <div id="success-rate-chart" style={{ height: '300px' }}></div>
        </div>
      </div>
      <div className="mt-6 bg-white p-4 rounded-lg shadow">
        <h3 className="text-lg font-semibold mb-4">最近请求</h3>
        <div className="overflow-x-auto">
          <table className="min-w-full">
            <thead>
              <tr>
                <th className="px-4 py-2">Agent</th>
                <th className="px-4 py-2">模型</th>
                <th className="px-4 py-2">Token</th>
                <th className="px-4 py-2">延迟</th>
                <th className="px-4 py-2">状态</th>
                <th className="px-4 py-2">时间</th>
              </tr>
            </thead>
            <tbody>
              {requests.slice(0, 10).map((req, index) => (
                <tr key={index} className={index % 2 === 0 ? 'bg-gray-50' : 'bg-white'}>
                  <td className="px-4 py-2">{req.agent}</td>
                  <td className="px-4 py-2">{req.model}</td>
                  <td className="px-4 py-2">{req.totalTokens}</td>
                  <td className="px-4 py-2">{req.latency.toFixed(2)}ms</td>
                  <td className="px-4 py-2">
                    <span className={`px-2 py-1 rounded ${req.status === 'success' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}`}>
                      {req.status}
                    </span>
                  </td>
                  <td className="px-4 py-2">{new Date(req.timestamp).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

export default GatewayMonitorPage
