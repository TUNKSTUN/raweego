import React from "react";
import { Outlet } from "react-router-dom";

class ErrorBoundary extends React.Component {
  constructor(props) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error) {
    return { hasError: true, error };
  }

  componentDidCatch(error, errorInfo) {
    console.error("Captured by Global ErrorBoundary:", error, errorInfo);
  }

  render() {
    if (this.state.hasError) {
      const error = this.state.error;
      return (
        <div style={{ 
          display: 'flex', 
          flexDirection: 'column',
          justifyContent: 'center', 
          alignItems: 'center', 
          height: '100vh', 
          background: '#0a0a0b',
          fontFamily: 'Inter, system-ui, sans-serif',
          color: 'white',
          padding: '20px',
          textAlign: 'center'
        }}>
          <h1 style={{ color: '#ff3366', fontSize: '3rem', marginBottom: '1rem', fontWeight: 900 }}>Application Error</h1>
          <p style={{ color: '#888', marginBottom: '2rem' }}>We captured an error in the webapp and logged it to the console.</p>
          
          <div style={{ 
            background: 'rgba(255, 51, 102, 0.1)', 
            border: '1px solid rgba(255, 51, 102, 0.3)',
            padding: '20px',
            borderRadius: '12px',
            maxWidth: '600px',
            width: '100%',
            overflowX: 'auto',
            textAlign: 'left'
          }}>
            <pre style={{ margin: 0, fontFamily: 'monospace', fontSize: '0.85rem', color: '#ff88aa' }}>
              {error instanceof Error 
                ? error.stack || error.message 
                : String(error)
              }
            </pre>
          </div>
          
          <button 
            onClick={() => window.location.href = '/'}
            style={{
              marginTop: '2rem',
              background: '#ff3366',
              color: 'white',
              border: 'none',
              padding: '12px 24px',
              borderRadius: '8px',
              fontWeight: 600,
              cursor: 'pointer'
            }}
          >
            Return Home
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}

export default function RootLayout() {
  return (
    <ErrorBoundary>
      <Outlet />
    </ErrorBoundary>
  );
}
