export function Footer() {
  return (
    <footer className="app-footer">
      <span>© {new Date().getFullYear()} Recrutamento &amp; Seleção</span>
      <span className="footer-sep">·</span>
      <span>Construído com Go + React</span>
    </footer>
  );
}
