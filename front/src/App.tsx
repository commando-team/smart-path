import { useEffect, useState } from 'react'
import { Channels } from './pages/Channels'
import { Compare } from './pages/Compare'
import { Overview } from './pages/Overview'
import { PaymentDetails, Payments } from './pages/Payments'

const NAV = [
  { path: '/', label: 'Обзор' },
  { path: '/payments', label: 'Платежи' },
  { path: '/channels', label: 'Каналы' },
  { path: '/compare', label: 'Сравнение' },
]

function useHashPath() {
  const read = () => location.hash.replace(/^#/, '') || '/'
  const [path, setPath] = useState(read)
  useEffect(() => {
    const on = () => {
      setPath(read())
      window.scrollTo(0, 0)
    }
    addEventListener('hashchange', on)
    return () => removeEventListener('hashchange', on)
  }, [])
  return path
}

export default function App() {
  const path = useHashPath()
  const section = '/' + (path.split('/')[1] ?? '')
  const paymentId = path.match(/^\/payments\/([0-9a-f-]{36})$/)?.[1]

  let page
  if (paymentId) page = <PaymentDetails key={paymentId} id={paymentId} />
  else if (section === '/payments') page = <Payments />
  else if (section === '/channels') page = <Channels />
  else if (section === '/compare') page = <Compare />
  else page = <Overview />

  return (
    <div className="app">
      <header className="top">
        <span className="logo">smartpath</span>
        <nav>
          {NAV.map((n) => (
            <a key={n.path} href={`#${n.path}`} className={section === n.path ? 'active' : ''}>
              {n.label}
            </a>
          ))}
        </nav>
      </header>
      <main>{page}</main>
    </div>
  )
}
