import { Link, useParams } from "wouter";

export default function BookDetail() {
  const { id } = useParams<{ id: string }>();

  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-4">
      <h1 className="text-2xl font-semibold">Book #{id}</h1>
      <Link href="/" className="text-sm underline">
        Back to dashboard
      </Link>
    </main>
  );
}
