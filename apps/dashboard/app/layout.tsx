import "./style.css";
import { GeistSans } from "geist/font/sans";
export const metadata = { title: "STRATOS · Inference console" };
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={GeistSans.className}>
      <body>{children}</body>
    </html>
  );
}
