import { Link } from "wouter";

export default function Dashboard() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-4">
      <h1 className="text-2xl font-semibold">My BookLex</h1>
      <Link href="/settings" className="text-sm underline">
        Settings
      </Link>
    </main>
  );
}
