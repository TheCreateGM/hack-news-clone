import React from "react";
import { Link } from "react-router-dom";
import { timeAgo } from "../utils/time";

interface Item {
  id: number;
  title?: string;
  url?: string;
  by?: string;
  score?: number;
  descendants?: number;
  time: number;
  type: string;
}

export default function StoryCard({ item, index }: { item: Item; index: number }) {
  let host = "";
  try {
    host = item.url ? new URL(item.url).host.replace(/^www\./, "") : "";
  } catch {}
  return (
    <div className="story">
      <div className="index">{index}.</div>
      <div className="content">
        <a className="title" href={item.url || `/item/${item.id}`} target={item.url ? "_blank" : "_self"} rel="noreferrer" title={item.title}>
          {item.title}
        </a>
        {host && <span className="host"> ({host})</span>}
        <div className="meta">
          {item.score ?? 0} points by <Link to={`/user/${item.by}`}>{item.by}</Link> {timeAgo(item.time)} | <Link to={`/item/${item.id}`}>{item.descendants ?? 0} comments</Link>
        </div>
      </div>
    </div>
  );
}
