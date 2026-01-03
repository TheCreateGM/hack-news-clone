import React from "react";
import { Link } from "react-router-dom";
export default function NotFoundPage() {
  return (
    <div style={{ padding: 16 }}>
      <h3>Page not found</h3>
      <p>Go back to the <Link to="/">home</Link>.</p>
    </div>
  );
}
