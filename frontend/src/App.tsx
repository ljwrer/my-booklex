import { Link, Route, Router, Switch } from "wouter";
import { useHashLocation } from "wouter/use-hash-location";
import Dashboard from "./pages/Dashboard";
import BookDetail from "./pages/BookDetail";
import Settings from "./pages/Settings";
import KnownWords from "./pages/KnownWords";
import LookupPopup from "./pages/LookupPopup";

function NotFound() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-4">
      <h1 className="text-2xl font-semibold">Page not found</h1>
      <Link href="/" className="text-sm underline">
        Back to dashboard
      </Link>
    </main>
  );
}

function App() {
  return (
    <Router hook={useHashLocation}>
      <Switch>
        <Route path="/" component={Dashboard} />
        <Route path="/books/:id" component={BookDetail} />
        <Route path="/known-words" component={KnownWords} />
        <Route path="/settings" component={Settings} />
        <Route path="/lookup" component={LookupPopup} />
        <Route component={NotFound} />
      </Switch>
    </Router>
  );
}

export default App;
