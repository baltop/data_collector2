import { DollarSign, Users, Activity, Clock } from "lucide-react";

const metrics = [
    {
        label: "Total Revenue",
        value: "$45,231.89",
        change: "+20.1% from last month",
        icon: DollarSign,
        trend: "up",
    },
    {
        label: "Active Users",
        value: "+2350",
        change: "+180.1% from last month",
        icon: Users,
        trend: "up",
    },
    {
        label: "System Health",
        value: "99.99%",
        change: "+0.01% from last month",
        icon: Activity,
        trend: "up",
    },
    {
        label: "Avg. Response Time",
        value: "24ms",
        change: "-4ms from last month",
        icon: Clock,
        trend: "down",
    },
];

export function SummaryCards() {
    return (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            {metrics.map((metric, i) => {
                const Icon = metric.icon;
                return (
                    <div
                        key={i}
                        className="p-6 rounded-xl bg-[var(--card)] border border-[var(--border)] shadow-sm hover:shadow-md transition-shadow"
                    >
                        <div className="flex items-center justify-between space-y-0 pb-2">
                            <h3 className="tracking-tight text-sm font-medium text-[var(--muted-foreground)]">
                                {metric.label}
                            </h3>
                            <div className="p-2 bg-[var(--secondary)] rounded-full">
                                <Icon className="h-4 w-4 text-[var(--primary)]" />
                            </div>
                        </div>
                        <div>
                            <div className="text-2xl font-bold text-[var(--foreground)] mt-2">
                                {metric.value}
                            </div>
                            <p className="text-xs text-[var(--muted-foreground)] mt-1">
                                {metric.change}
                            </p>
                        </div>
                    </div>
                );
            })}
        </div>
    );
}
