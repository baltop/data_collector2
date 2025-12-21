"use client";

import { MoreHorizontal } from "lucide-react";

const transactions = [
    {
        id: "TRX-9871",
        user: "Alice Smith",
        email: "alice@example.com",
        amount: "250.00",
        status: "Success",
        date: "2024-12-20",
    },
    {
        id: "TRX-9872",
        user: "Bob Jones",
        email: "bob@example.com",
        amount: "150.00",
        status: "Processing",
        date: "2024-12-19",
    },
    {
        id: "TRX-9873",
        user: "Charlie Brown",
        email: "charlie@example.com",
        amount: "450.00",
        status: "Success",
        date: "2024-12-19",
    },
    {
        id: "TRX-9874",
        user: "Diana Prince",
        email: "diana@example.com",
        amount: "120.00",
        status: "Failed",
        date: "2024-12-18",
    },
    {
        id: "TRX-9875",
        user: "Evan Wright",
        email: "evan@example.com",
        amount: "85.00",
        status: "Success",
        date: "2024-12-18",
    },
];

export function RecentTransactions() {
    return (
        <div className="col-span-3 rounded-xl border border-[var(--border)] bg-[var(--card)] shadow-sm">
            <div className="p-6 pb-4">
                <h3 className="font-semibold text-[var(--foreground)]">Recent Activity</h3>
                <p className="text-sm text-[var(--muted-foreground)]">
                    Latest data collection tasks and system events
                </p>
            </div>
            <div className="p-0">
                <div className="w-full overflow-auto">
                    <table className="w-full caption-bottom text-sm">
                        <thead className="[&_tr]:border-b">
                            <tr className="border-[var(--border)] transition-colors hover:bg-[var(--muted)]/50 data-[state=selected]:bg-[var(--muted)]">
                                <th className="h-12 px-6 text-left align-middle font-medium text-[var(--muted-foreground)]">ID</th>
                                <th className="h-12 px-6 text-left align-middle font-medium text-[var(--muted-foreground)]">User</th>
                                <th className="h-12 px-6 text-left align-middle font-medium text-[var(--muted-foreground)]">Status</th>
                                <th className="h-12 px-6 text-left align-middle font-medium text-[var(--muted-foreground)]">Date</th>
                                <th className="h-12 px-6 text-right align-middle font-medium text-[var(--muted-foreground)]">Amount</th>
                                <th className="h-12 px-6 text-right align-middle font-medium text-[var(--muted-foreground)]">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="[&_tr:last-child]:border-0">
                            {transactions.map((trx) => (
                                <tr key={trx.id} className="border-b border-[var(--border)] transition-colors hover:bg-[var(--muted)]/50">
                                    <td className="p-6 align-middle font-medium">{trx.id}</td>
                                    <td className="p-6 align-middle">
                                        <div className="flex flex-col">
                                            <span className="font-medium">{trx.user}</span>
                                            <span className="text-xs text-[var(--muted-foreground)]">{trx.email}</span>
                                        </div>
                                    </td>
                                    <td className="p-6 align-middle">
                                        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold
                                    ${trx.status === 'Success' ? 'bg-green-100 text-green-800' :
                                                trx.status === 'Processing' ? 'bg-blue-100 text-blue-800' :
                                                    'bg-red-100 text-red-800'}`}>
                                            {trx.status}
                                        </span>
                                    </td>
                                    <td className="p-6 align-middle text-[var(--muted-foreground)]">{trx.date}</td>
                                    <td className="p-6 align-middle text-right">${trx.amount}</td>
                                    <td className="p-6 align-middle text-right">
                                        <button className="p-2 hover:bg-[var(--secondary)] rounded-md">
                                            <MoreHorizontal className="w-4 h-4" />
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    );
}
