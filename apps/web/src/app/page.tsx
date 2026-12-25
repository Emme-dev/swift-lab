const areas = [
  { href: "/app", label: "Workspace" },
  { href: "/studio", label: "Studio" },
  { href: "/portal", label: "Portal" },
  { href: "/admin", label: "Admin" },
];

export default function HomePage() {
  return (
    <main>
      <h1>Swift Lab</h1>
      <p>Choose an area to continue.</p>
      <nav aria-label="Application areas">
        <ul>
          {areas.map((area) => (
            <li key={area.href}>
              <a href={area.href}>{area.label}</a>
            </li>
          ))}
        </ul>
      </nav>
    </main>
  );
}
