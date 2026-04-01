import React, { useState } from 'react'
import SystemMonitorPage from './pages/SystemMonitorPage'
import GatewayMonitorPage from './pages/GatewayMonitorPage'
import CostAnalysisPage from './pages/CostAnalysisPage'

function App() {
  const [activePage, setActivePage] = useState('system')

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <h1 className="text-xl font-bold text-gray-900">OpenClaw Monitor</h1>
            </div>
            <nav className="flex items-center space-x-4">
              <button
                onClick={() => setActivePage('system')}
                className={`px-3 py-2 rounded-md text-sm font-medium ${activePage === 'system' ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'}`}
              >
                系统监控
              </button>
              <button
                onClick={() => setActivePage('gateway')}
                className={`px-3 py-2 rounded-md text-sm font-medium ${activePage === 'gateway' ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'}`}
              >
                Gateway 监控
              </button>
              <button
                onClick={() => setActivePage('cost')}
                className={`px-3 py-2 rounded-md text-sm font-medium ${activePage === 'cost' ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'}`}
              >
                成本分析
              </button>
            </nav>
          </div>
        </div>
      </header>
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {activePage === 'system' && <SystemMonitorPage />}
        {activePage === 'gateway' && <GatewayMonitorPage />}
        {activePage === 'cost' && <CostAnalysisPage />}
      </main>
    </div>
  )
}

export default App
