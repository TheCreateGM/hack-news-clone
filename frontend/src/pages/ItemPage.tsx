import React, { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { apiGet } from "../api";
import { timeAgo } from "../utils/time";

interface Item {
  id: number;
  by: string;
  kids?: number[];
  text?: string;
  time: number;
  title?: string;
  url?: string;
  type: string;
}

function Comment({ id }: { id: number }) {
  const [item, setItem] = useState<Item | undefined>();
  useEffect(() => {
    apiGet(`/api/item/${id}`).then(setItem).catch(() => {});
  }, [id]);
  if (!item) return null;
  return (
    <div className="comment">
      <div className="meta">
        <Link to={`/user/${item.by}`}>{item.by}</Link> {timeAgo(item.time)}
      </div>
      <div className="text" dangerouslySetInnerHTML={{ __html: item.text || "" }} />
      {item.kids?.map((k) => (
        <Comment key={k} id={k} />
      ))}
    </div>
  );
}

export default function ItemPage() {
  const { id } = useParams();
  const [item, setItem] = useState<Item | undefined>();
  const [error, setError] = useState<string | undefined>();
  useEffect(() => {
    if (id) {
      setError(undefined);
      setItem(undefined);
      apiGet(`/api/item/${id}`).then(setItem).catch((e) => setError(String(e)));
    }
  }, [id]);
  if (!item && !error) return (
    <div className="item-page">
      <div className="skeleton" style={{ height: 20, width: "70%", borderRadius: 3 }} />
      <div className="skeleton" style={{ height: 14, width: 220, borderRadius: 3, marginTop: 8 }} />
    </div>
  );
  if (error) return <div style={{ padding: 12, background: "#fff3f3", border: "1px solid #ffd6d6", color: "#b00020", borderRadius: 4 }}>Failed to load. Please try again.</div>;
  let host = "";
  try {
    host = item!.url ? new URL(item!.url).host.replace(/^www\./, "") : "";
  } catch {}
  return (
    <div className="item-page">
      <h3>
        <a href={item!.url} target="_blank" rel="noreferrer">
          {item!.title}
        </a>
        {host && <span className="host"> ({host})</span>}
      </h3>
      <div className="meta">
        by <Link to={`/user/${item!.by}`}>{item!.by}</Link> {timeAgo(item!.time)}
      </div>
      <div className="comments">
        {item!.kids?.map((k) => (
          <Comment key={k} id={k} />
        ))}
      </div>
    </div>
  );
}
