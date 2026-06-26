import { motion, AnimatePresence } from "framer-motion";
import { Headphones, Menu, X } from "lucide-react";
import { Link, useNavigate } from "react-router-dom";
import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import logoImg from "../assets/images/logo_typography.png";

export function Navbar() {
  const [isOpen, setIsOpen] = useState(false);
  const { user, signOut } = useAuth();
  const navigate = useNavigate();

  const handleLogout = async () => {
    await signOut();
    navigate("/");
  };

  return (
    <>
      <motion.nav
        className="navbar"
        initial={{ y: -80 }}
        animate={{ y: 0 }}
        transition={{ duration: 0.6, ease: [0.16, 1, 0.3, 1] }}
      >
        <div className="container">
          <Link
            to="/"
            className="nav-brand"
            style={{ display: "flex", alignItems: "center" }}
          >
            <img
              src={logoImg}
              alt="RaweeGo Logo"
              style={{ height: "clamp(50px, 8vw, 70px)" }}
            />
          </Link>

          <div className="nav-links">
            <Link to="/pricing" className="nav-link">
              Pricing
            </Link>
            <Link to="/about" className="nav-link">
              About
            </Link>
            <Link to="/contact" className="nav-link">
              Contact
            </Link>
            {user ? (
              <div
                style={{
                  display: "flex",
                  gap: "1rem",
                  alignItems: "center",
                  marginLeft: "1rem",
                }}
              >
                <Link
                  to="/dashboard"
                  className="btn"
                  style={{ padding: "0.5rem 1rem", fontSize: "0.85rem" }}
                >
                  Dashboard
                </Link>
                <button
                  onClick={handleLogout}
                  className="btn btn-outline"
                  style={{ padding: "0.5rem 1rem", fontSize: "0.85rem" }}
                >
                  Logout
                </button>
              </div>
            ) : (
              <div
                style={{
                  display: "flex",
                  gap: "1rem",
                  alignItems: "center",
                  marginLeft: "1rem",
                }}
              >
                <Link to="/coming-soon" className="nav-link">
                  Sign In
                </Link>
                <Link
                  to="/coming-soon"
                  className="btn"
                  style={{ padding: "0.5rem 1rem", fontSize: "0.85rem" }}
                >
                  Get Started
                </Link>
              </div>
            )}
          </div>

          {/* Mobile Menu Toggle */}
          <button
            className="mobile-menu-btn"
            onClick={() => setIsOpen(true)}
            aria-label="Open Menu"
          >
            <Menu size={28} color="white" />
          </button>
        </div>
      </motion.nav>

      {/* Mobile Fullscreen Menu */}
      <AnimatePresence>
        {isOpen && (
          <motion.div
            className="mobile-menu-overlay"
            initial={{ opacity: 0, y: "-100%" }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: "-100%" }}
            transition={{ duration: 0.4, ease: [0.16, 1, 0.3, 1] }}
          >
            <div className="mobile-menu-header">
              <Link
                to="/"
                className="nav-brand"
                onClick={() => setIsOpen(false)}
                style={{ display: "flex", alignItems: "center" }}
              >
                <img
                  src={logoImg}
                  alt="RaweeGo Logo"
                  style={{ height: "32px" }}
                />
              </Link>
              <button
                className="mobile-menu-btn"
                onClick={() => setIsOpen(false)}
                aria-label="Close Menu"
              >
                <X size={28} color="white" />
              </button>
            </div>

            <div className="mobile-menu-links">
              <Link
                to="/pricing"
                className="mobile-nav-link"
                onClick={() => setIsOpen(false)}
              >
                Pricing
              </Link>
              <Link
                to="/about"
                className="mobile-nav-link"
                onClick={() => setIsOpen(false)}
              >
                About
              </Link>
              <Link
                to="/contact"
                className="mobile-nav-link"
                onClick={() => setIsOpen(false)}
              >
                Contact
              </Link>
              {user ? (
                <>
                  <Link
                    to="/dashboard"
                    className="btn"
                    onClick={() => setIsOpen(false)}
                    style={{ width: "80%" }}
                  >
                    Dashboard
                  </Link>
                  <button
                    onClick={() => {
                      handleLogout();
                      setIsOpen(false);
                    }}
                    className="btn btn-outline"
                    style={{ width: "80%" }}
                  >
                    Logout
                  </button>
                </>
              ) : (
                <>
                  <Link
                    to="/coming-soon"
                    className="mobile-nav-link"
                    onClick={() => setIsOpen(false)}
                  >
                    Sign In
                  </Link>
                  <Link
                    to="/coming-soon"
                    className="btn"
                    onClick={() => setIsOpen(false)}
                    style={{ width: "80%" }}
                  >
                    Get Started
                  </Link>
                </>
              )}
              <a
                href="https://github.com/raweego"
                target="_blank"
                rel="noreferrer"
                className="mobile-nav-link"
                style={{ fontSize: "1.5rem", marginTop: "1rem" }}
              >
                GitHub
              </a>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </>
  );
}
