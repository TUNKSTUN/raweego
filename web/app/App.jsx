import { Suspense, lazy } from "react";
import { Routes, Route } from "react-router-dom";
import RootLayout from "./layouts/RootLayout";

// Lazy load routes to preserve code splitting
const Index = lazy(() => import("./routes/_index.jsx"));
const Player = lazy(() => import("./routes/player.jsx"));
const About = lazy(() => import("./routes/about.jsx"));
const Contact = lazy(() => import("./routes/contact.jsx"));
const Docs = lazy(() => import("./routes/docs.jsx"));
const Engine = lazy(() => import("./routes/engine.jsx"));
const Pricing = lazy(() => import("./routes/pricing.jsx"));
const Privacy = lazy(() => import("./routes/privacy.jsx"));
const Terms = lazy(() => import("./routes/terms.jsx"));
const Login = lazy(() => import("./routes/login.jsx"));
const Register = lazy(() => import("./routes/register.jsx"));
const Dashboard = lazy(() => import("./routes/dashboard.jsx"));
const ComingSoon = lazy(() => import("./routes/coming-soon.jsx"));

// Temporary fallback loader while lazy components load
function PageLoader() {
  return (
    <div style={{ display: "flex", justifyContent: "center", alignItems: "center", height: "100vh", background: "var(--bg-color)" }}>
      <div style={{ width: "40px", height: "40px", border: "4px solid rgba(255,51,102,0.2)", borderTopColor: "#ff3366", borderRadius: "50%", animation: "spin 1s linear infinite" }}></div>
    </div>
  );
}

export default function App() {
  return (
    <Routes>
      <Route element={<RootLayout />}>
        <Route path="/" element={<Suspense fallback={<PageLoader />}><Index /></Suspense>} />
        <Route path="player" element={<Suspense fallback={<PageLoader />}><Player /></Suspense>} />
        <Route path="about" element={<Suspense fallback={<PageLoader />}><About /></Suspense>} />
        <Route path="contact" element={<Suspense fallback={<PageLoader />}><Contact /></Suspense>} />
        <Route path="docs" element={<Suspense fallback={<PageLoader />}><Docs /></Suspense>} />
        <Route path="engine" element={<Suspense fallback={<PageLoader />}><Engine /></Suspense>} />
        <Route path="pricing" element={<Suspense fallback={<PageLoader />}><Pricing /></Suspense>} />
        <Route path="privacy" element={<Suspense fallback={<PageLoader />}><Privacy /></Suspense>} />
        <Route path="terms" element={<Suspense fallback={<PageLoader />}><Terms /></Suspense>} />
        <Route path="login" element={<Suspense fallback={<PageLoader />}><Login /></Suspense>} />
        <Route path="register" element={<Suspense fallback={<PageLoader />}><Register /></Suspense>} />
        <Route path="dashboard" element={<Suspense fallback={<PageLoader />}><Dashboard /></Suspense>} />
        <Route path="coming-soon" element={<Suspense fallback={<PageLoader />}><ComingSoon /></Suspense>} />
      </Route>
    </Routes>
  );
}
