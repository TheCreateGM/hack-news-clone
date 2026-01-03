import React, { useEffect, useState } from "react";
import { Link, NavLink } from "react-router-dom";

export default function Navbar() {
  const tabs = [
    { to: "/top", label: "top" },
    { to: "/new", label: "new" },
    { to: "/best", label: "best" },
    { to: "/ask", label: "ask" },
    { to: "/show", label: "show" },
    { to: "/jobs", label: "jobs" },
  ];
  const [isDark, setIsDark] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)");
    setIsDark(mq?.matches || false);
  }, []);
  return (
    <div className="nav">
      <div className="nav-inner">
        <Link className="brand" to="/">
          <span className="logo">Y</span> Hacker News
        </Link>
        <nav>
          {tabs.map((t) => (
            <NavLink key={t.to} to={t.to} className={({ isActive }) => (isActive ? "active" : "")}>{t.label}</NavLink>
          ))}
        </nav>
        <div style={{ marginLeft: "auto", color: "#000", opacity: .7 }}>{isDark ? "🌙" : "☀️"}</div>
      </div>
    </div>
  );
}
