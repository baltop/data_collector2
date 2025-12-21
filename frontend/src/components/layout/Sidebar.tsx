"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Database,
  GitBranch,
  Boxes,
  Settings,
  LayoutDashboard,
  FileSearch,
} from "lucide-react";
import { cn } from "@/lib/utils";

const navItems = [
  { href: "/", icon: LayoutDashboard, label: "대시보드", disabled: false },
  { href: "/sources", icon: Database, label: "데이터 소스", disabled: false },
  { href: "/ontology", icon: Boxes, label: "온톨로지", disabled: false },
  { href: "/mapping", icon: GitBranch, label: "매핑", disabled: false },
  { href: "/explorer", icon: FileSearch, label: "탐색기", disabled: true },
  { href: "/settings", icon: Settings, label: "설정", disabled: true },
];

export function Sidebar() {
  const pathname = usePathname();

  return (
    <aside className="w-64 bg-[var(--sidebar-bg)] text-[var(--sidebar-fg)] min-h-[calc(100vh-4rem)] p-4 flex flex-col">
      <div className="mb-8 px-2">
        {/* Sidebar Header if needed, otherwise nav starts immediately */}
      </div>
      <nav className="space-y-1 flex-1">
        {navItems.map((item) => {
          // Adjust logic for dashboard active state since it is root
          const isActive = item.href === "/"
            ? pathname === "/"
            : pathname.startsWith(item.href);

          const Icon = item.icon;

          if (item.disabled && item.href !== "/") { // Enable dashboard, keep others disabled if needed
            return (
              <div
                key={item.href}
                className="flex items-center gap-3 px-3 py-2.5 rounded-lg text-[var(--sidebar-muted)] opacity-50 cursor-not-allowed"
              >
                <Icon className="w-5 h-5" />
                <span className="text-sm font-medium">{item.label}</span>
                <span className="ml-auto text-xs bg-[var(--sidebar-bg)] border border-[var(--sidebar-muted)] px-1.5 py-0.5 rounded opacity-60">
                  준비중
                </span>
              </div>
            );
          }

          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 px-3 py-2.5 rounded-lg transition-all duration-200",
                isActive
                  ? "bg-white/10 text-white shadow-sm"
                  : "text-[var(--sidebar-muted)] hover:text-white hover:bg-white/5"
              )}
            >
              <Icon className="w-5 h-5" />
              <span className="text-sm font-medium">{item.label}</span>
            </Link>
          );
        })}
      </nav>

      <div className="mt-8 p-4 bg-white/5 rounded-xl border border-white/10">
        <h4 className="font-medium text-sm text-white mb-1">
          Enterprise Plan
        </h4>
        <p className="text-xs text-[var(--sidebar-muted)]">
          데이터 수집 및 분석
        </p>
      </div>
    </aside>
  );
}
