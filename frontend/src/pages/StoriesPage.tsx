import React, { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import StoryCard from "../components/StoryCard";
import { apiGet } from "../api";

interface Item {
  id: number;
  time: number;
  title?: string;
  by?: string;
  url?: string;
  score?: number;
  descendants?: number;
  type: string;
}

interface Resp {
  items: Item[];
  total: number;
  page: number;
  limit: number;
}

export default function StoriesPage({ list }: { list: string }) {
  const [data, setData] = useState<Resp | undefined>();
  const [error, setError] = useState<string | undefined>();
  const location = useLocation();
  const navigate = useNavigate();
  const qs = new URLSearchParams(location.search);
  const page = Math.max(parseInt(qs.get("page") || "1", 10), 1);
  const limit = 30;

  useEffect(() => {
    setError(undefined);
    setData(undefined);
    apiGet(`/api/${list}?page=${page}&limit=${limit}`)
      .then(setData)
      .catch((e) => setError(String(e)));
  }, [list, page]);

  const totalPages = useMemo(() => (data ? Math.ceil(data.total / limit) : 0), [data]);
  const goto = (p: number) => navigate({ pathname: location.pathname, search: `?page=${p}` });

  return (
    <div className="list">
      {!data && !error && (
        <>
          {Array.from({ length: 10 }).map((_, i) => (
            <div className="story-skel" key={i}>
              <div className="index skeleton" />
              <div style={{ flex: 1 }}>
                <div className="title skeleton" />
                <div className="meta skeleton" />
              </div>
            </div>
          ))}
        </>
      )}
      {error && (
        <div style={{ padding: 12, background: "#fff3f3", border: "1px solid #ffd6d6", color: "#b00020", borderRadius: 4 }}>
          Failed to load stories. <button onClick={() => navigate(0)} style={{ marginLeft: 8 }}>Retry</button>
        </div>
      )}
      {data?.items.map((it, idx) => (
        <StoryCard key={it.id} item={it} index={(page - 1) * limit + idx + 1} />
      ))}
      <div className="pager">
        <button disabled={page <= 1} onClick={() => goto(page - 1)}>
          Prev
        </button>
        <span>
          Page {page}
          {totalPages ? ` / ${totalPages}` : ``}
        </span>
        <button disabled={!!totalPages && page >= totalPages} onClick={() => goto(page + 1)}>
          More
        </button>
      </div>
    </div>
  );
}
