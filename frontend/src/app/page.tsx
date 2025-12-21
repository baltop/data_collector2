import { SummaryCards } from "@/components/dashboard/SummaryCards";
import { AnalyticsChart } from "@/components/dashboard/AnalyticsChart";
import { RecentTransactions } from "@/components/dashboard/RecentTransactions";

export default function Home() {
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold tracking-tight text-[var(--foreground)]">Dashboard</h2>
        <div className="flex items-center space-x-2">
          <button className="px-4 py-2 bg-[var(--primary)] text-white text-sm font-medium rounded-lg hover:bg-[var(--primary-hover)] transition-colors shadow-sm">
            Download Report
          </button>
        </div>
      </div>

      <SummaryCards />

      <div className="grid grid-cols-1 lg:grid-cols-7 gap-6">
        <div className="col-span-1 lg:col-span-4">
          <AnalyticsChart />
        </div>
        <div className="col-span-1 lg:col-span-3">
          <RecentTransactions />
        </div>
      </div>
    </div>
  );
}
