/// <reference types="vite/client" />
import type { ReactNode } from "react";
import {
  HeadContent,
  Outlet,
  Scripts,
  createRootRoute,
} from "@tanstack/react-router";
import { WorkspaceProvider } from "@/modules/workspace/model/workspace-context";
import { WorkspaceShellContainer } from "@/modules/workspace/ui/WorkspaceShellContainer";
import appCss from "@/styles/app.css?url";

const THEME_INIT_SCRIPT = `(function(){try{var t=localStorage.getItem("accountings-pro-theme");document.documentElement.dataset.theme=t==="light"?"light":"dark";}catch(e){document.documentElement.dataset.theme="dark";}})();`;

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: "Accountings Pro — AI-First Accounting Workspace" },
    ],
    links: [{ rel: "stylesheet", href: appCss }],
  }),
  component: RootComponent,
});

function RootComponent() {
  return (
    <RootDocument>
      <WorkspaceProvider>
        <WorkspaceShellContainer>
          <Outlet />
        </WorkspaceShellContainer>
      </WorkspaceProvider>
    </RootDocument>
  );
}

interface RootDocumentProps {
  children: ReactNode;
}

function RootDocument({ children }: Readonly<RootDocumentProps>) {
  return (
    <html lang="en" data-theme="dark" suppressHydrationWarning>
      <head>
        <HeadContent />
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body className="min-h-screen bg-canvas text-ink antialiased">
        {children}
        <Scripts />
      </body>
    </html>
  );
}
