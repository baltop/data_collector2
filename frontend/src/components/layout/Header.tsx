"use client";

import { Layers, Bell, User } from "lucide-react";

export function Header() {
  return (
    <header className="h-16 bg-[var(--card)] border-b border-[var(--border)] px-6 flex items-center justify-between sticky top-0 z-40">
      <div className="flex items-center gap-3">
        {/* Brand/Logo Area - kept simple or moved to sidebar top if sidebar covers full height. 
            In the current layout.tsx, Header is ABOVE Sidebar + Main content.
            Ideally for "sidebar left, header top" layout where sidebar is full height, layout needs change.
            But for now I'll keep the structure but make the header look good. 
        */}
        <div className="w-9 h-9 rounded-lg bg-[var(--primary)] flex items-center justify-center">
          <Layers className="w-5 h-5 text-white" />
        </div>
        <div>
          <h1 className="font-bold text-[var(--foreground)] leading-tight">O-OS</h1>
          <p className="text-xs text-[var(--muted-foreground)]">Enterprise Platform</p>
        </div>
      </div>

      <div className="flex-1 px-12 max-w-2xl">
        <div className="relative">
          <input
            type="text"
            placeholder="Search..."
            className="w-full h-10 pl-10 pr-4 bg-[var(--secondary)] border-none rounded-lg text-sm text-[var(--foreground)] focus:ring-2 focus:ring-[var(--primary)]/20 outline-none"
          />
          <svg
            className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[var(--muted-foreground)]"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
        </div>
      </div>

      <div className="flex items-center gap-3">
        <button className="p-2 rounded-lg text-[var(--muted-foreground)] hover:text-[var(--primary)] hover:bg-[var(--secondary)] transition-colors relative">
          <Bell className="w-5 h-5" />
          <span className="absolute top-2 right-2 w-2 h-2 bg-red-500 rounded-full border border-[var(--card)]"></span>
        </button>
        <div className="w-8 h-8 rounded-full bg-[var(--secondary)] flex items-center justify-center border border-[var(--border)] text-[var(--muted-foreground)]">
          <User className="w-4 h-4" />
        </div>
      </div>
    </header>
  );
}
