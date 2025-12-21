"use client";

import { cn } from "@/lib/utils";

export function AnalyticsChart() {
    return (
        <div className="col-span-4 rounded-xl border border-[var(--border)] bg-[var(--card)] shadow-sm">
            <div className="p-6 flex flex-row items-center justify-between space-y-0 pb-2">
                <div className="space-y-1">
                    <h3 className="font-semibold text-[var(--foreground)]">Overview</h3>
                    <p className="text-sm text-[var(--muted-foreground)]">
                        Monthly performance analytics
                    </p>
                </div>
                <div className="flex items-center space-x-2">
                    <select className="h-9 rounded-md border border-[var(--input)] bg-[var(--card)] px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-[var(--ring)]">
                        <option>Last 30 days</option>
                        <option>Last 3 months</option>
                        <option>Last year</option>
                    </select>
                </div>
            </div>
            <div className="p-6 pt-4 pl-2">
                <div className="h-[350px] w-full flex items-end justify-between gap-2 px-4 relative overflow-hidden">
                    {/* Simple visual representation of a chart using CSS bars for now for reliability without complex libraries */}
                    {/* We can use a SVG path for a smooth curve to match the design better */}
                    <svg className="absolute inset-0 w-full h-full p-6 text-[var(--primary)] text-opacity-20" viewBox="0 0 100 50" preserveAspectRatio="none">
                        <path d="M0 50 L0 30 Q10 20 20 35 T40 30 T60 10 T80 20 T100 5 L100 50 Z" fill="currentColor" />
                        <path d="M0 30 Q10 20 20 35 T40 30 T60 10 T80 20 T100 5" fill="none" stroke="currentColor" strokeWidth="0.5" className="text-[var(--primary)] text-opacity-100" />
                    </svg>

                    {/* Grid lines */}
                    <div className="absolute inset-0 p-6 flex flex-col justify-between pointer-events-none">
                        {[1, 2, 3, 4, 5].map((_, i) => (
                            <div key={i} className="w-full h-px bg-[var(--border)] border-dashed border-t" />
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}
