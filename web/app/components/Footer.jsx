import { Link } from "react-router-dom";
import FooterParticles from "./FooterParticles";
import logoTypography2 from "../assets/images/logo_typography222.png";

export default function Footer({ links }) {
  return (
    <footer className="footer-section">
      <div className="footer-particles">
        <FooterParticles />
      </div>

      <div className="footer-logo-wrapper">
        <img src={logoTypography2} alt="RaweeGo" className="footer-img" />
        <div className="footer-logo-fade" />
      </div>

      <div className="footer-content">
        <nav className="footer-links-container">
          {links.map((link) =>
            link.href ? (
              <a
                key={link.label}
                href={link.href}
                target={link.external ? "_blank" : undefined}
                rel={link.external ? "noreferrer" : undefined}
                className="footer-link"
              >
                {link.label}
              </a>
            ) : (
              <Link key={link.label} to={link.to} className="footer-link">
                {link.label}
              </Link>
            ),
          )}
        </nav>

        <div className="footer-divider" />

        <p className="footer-copyright">
          © {new Date().getFullYear()} RaweeGo. All rights reserved.
        </p>
      </div>
    </footer>
  );
}
