import { useEffect, useState } from 'react';
import { Footer } from './Footer';
import { Header } from './Header';
import { Sidebar } from './Sidebar';

const MOBILE_BREAKPOINT = 768;

export function AppShell({ children }: { children: React.ReactNode }) {
  const [isMobile, setIsMobile] = useState(() => window.innerWidth <= MOBILE_BREAKPOINT);
  const [sidebarOpen, setSidebarOpen] = useState(false);

  useEffect(() => {
    const handleResize = () => {
      const nextIsMobile = window.innerWidth <= MOBILE_BREAKPOINT;
      setIsMobile(nextIsMobile);

      if (!nextIsMobile) {
        setSidebarOpen(false);
      }
    };

    window.addEventListener('resize', handleResize);
    return () => window.removeEventListener('resize', handleResize);
  }, []);

  return (
    <div className={`app-shell${sidebarOpen ? ' sidebar-open' : ''}${isMobile ? ' is-mobile' : ' is-desktop'}`}>
      {isMobile && sidebarOpen && (
        <div
          className="sidebar-overlay"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      <Sidebar showCloseButton={isMobile} onClose={() => setSidebarOpen(false)} />

      <div className="app-body">
        <Header onMenuToggle={() => setSidebarOpen((value) => !value)} showMenuButton={isMobile} />
        <main className="app-main">{children}</main>
        <Footer />
      </div>
    </div>
  );
}
