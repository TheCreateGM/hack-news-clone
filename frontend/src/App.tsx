import React from "react";
import { Routes, Route, Navigate } from "react-router-dom";
import Navbar from "./components/Navbar";
import StoriesPage from "./pages/StoriesPage";
import ItemPage from "./pages/ItemPage";
import NotFoundPage from "./pages/NotFoundPage";

export default function App() {
  return (
    <div className="app">
      <Navbar />
      <div className="container">
        <Routes>
          <Route path="/" element={<Navigate to="/top" replace />} />
          <Route path="/top" element={<StoriesPage list="topstories" />} />
          <Route path="/new" element={<StoriesPage list="newstories" />} />
          <Route path="/best" element={<StoriesPage list="beststories" />} />
          <Route path="/ask" element={<StoriesPage list="askstories" />} />
          <Route path="/show" element={<StoriesPage list="showstories" />} />
          <Route path="/jobs" element={<StoriesPage list="jobstories" />} />
          <Route path="/item/:id" element={<ItemPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </div>
    </div>
  );
}
