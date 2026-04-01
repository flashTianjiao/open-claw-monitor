import React, { useEffect, useState } from 'react'
import axios from 'axios'
import * as echarts from 'echarts'

interface CostInfo {
  totalTokens: number
  promptTokens: number
  completionTokens: number
  estimatedCost: number
  currency: string
  period: string
  startTimestamp: string
  endTimestamp: string
}

const CostAnalysisPage: React.FC = () => {
  const [costs, setCosts] = useState<CostInfo | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchCosts = async () => {
    try {
      setLoading(true)
      const response = await axios.get('/api/v1/costs')
      setCosts(response.data)
      setError(null)
    } catch (err) {
      setError('获取成本信息失败')
      console.error(err)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchCosts()
    const interval = setInterval(fetchCosts, 10000) // 每10秒刷新一次
    return () => clearInterval(interval)
  }, [])

  useEffect(() => {
    if (costs) {
      // 初始化成本分析图表
      const costChart = echarts.init(document.getElementById('cost-chart'))
      costChart.setOption({
        title: {
          text: 'Token 使用分析',
          left: 'center'
        },
        tooltip: {
          trigger: 'item'
        },
        series: [{
          name: 'Token 使用',
          type: 'pie',
          radius: '70%',
          data: [
            { value: costs.promptTokens, name: '输入 Token' },
            { value: costs.completionTokens, name: '输出 Token' }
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
        costChart.resize()
      }

      window.addEventListener('resize', resizeHandler)
      return () => window.removeEventListener('resize', resizeHandler)
    }
  }, [costs])

  if (loading) {
    return <div className="text-center py-10">加载中...</div>
  }

  if (error) {
    return <div className="text-center py-10 text-red-500">{error}</div>
  }

  if (!costs) {
    return <div className="text-center py-10">无数据</div>
  }

  return (
    <div>
      <h2 className="text-2xl font-bold mb-6">成本分析</h2>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">成本概览</h3>
          <div className="space-y-4">
            <div>
              <div className="text-sm text-gray-500">总 Token</div>
              <div className="text-2xl font-bold">{costs.totalTokens.toLocaleString()}</div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <div className="text-sm text-gray-500">输入 Token</div>
                <div className="text-xl font-bold">{costs.promptTokens.toLocaleString()}</div>
              </div>
              <div>
                <div className="text-sm text-gray-500">输出 Token</div>
                <div className="text-xl font-bold">{costs.completionTokens.toLocaleString()}</div>
              </div>
            </div>
            <div>
              <div className="text-sm text-gray-500">预估成本</div>
              <div className="text-2xl font-bold text-green-600">{costs.currency} {costs.estimatedCost.toFixed(2)}</div>
            </div>
            <div>
              <div className="text-sm text-gray-500">统计周期</div>
              <div className="text-lg font-medium">{costs.period}</div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <div className="text-sm text-gray-500">开始时间</div>
                <div className="text-sm">{new Date(costs.startTimestamp).toLocaleString()}</div>
              </div>
              <div>
                <div className="text-sm text-gray-500">结束时间</div>
                <div className="text-sm">{new Date(costs.endTimestamp).toLocaleString()}</div>
              </div>
            </div>
          </div>
        </div>
        <div className="bg-white p-4 rounded-lg shadow">
          <h3 className="text-lg font-semibold mb-4">Token 使用分析</h3>
          <div id="cost-chart" style={{ height: '300px' }}></div>
        </div>
      </div>
      <div className="mt-6 bg-white p-4 rounded-lg shadow">
        <h3 className="text-lg font-semibold mb-4">成本明细</h3>
        <div className="overflow-x-auto">
          <table className="min-w-full">
            <thead>
              <tr>
                <th className="px-4 py-2">项目</th>
                <th className="px-4 py-2">数量</th>
                <th className="px-4 py-2">占比</th>
              </tr>
            </thead>
            <tbody>
              <tr className="bg-gray-50">
                <td className="px-4 py-2">输入 Token</td>
                <td className="px-4 py-2">{costs.promptTokens.toLocaleString()}</td>
                <td className="px-4 py-2">{((costs.promptTokens / costs.totalTokens) * 100).toFixed(2)}%</td>
              </tr>
              <tr>
                <td className="px-4 py-2">输出 Token</td>
                <td className="px-4 py-2">{costs.completionTokens.toLocaleString()}</td>
                <td className="px-4 py-2">{((costs.completionTokens / costs.totalTokens) * 100).toFixed(2)}%</td>
              </tr>
              <tr className="bg-gray-50 font-semibold">
                <td className="px-4 py-2">总计</td>
                <td className="px-4 py-2">{costs.totalTokens.toLocaleString()}</td>
                <td className="px-4 py-2">100.00%</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

export default CostAnalysisPage
