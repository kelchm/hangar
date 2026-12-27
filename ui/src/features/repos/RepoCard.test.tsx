import { cleanup, render, screen } from "@testing-library/react";
import type { ComponentProps } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Repo } from "@/api/types";
import { RepoCard } from "./RepoCard";

vi.mock("@/components/AppLink", () => ({
  AppLink: (props: ComponentProps<"a">) => <a {...props} />,
}));

afterEach(cleanup);

const repo: Repo = {
  id: "birdsong/dawn",
  type: "dataset",
  namespace: "birdsong",
  name: "dawn",
  visibility: "internal",
  default_branch: "main",
  mirror: false,
  gated: "",
  created_at: "2026-12-01T00:00:00Z",
  updated_at: "2026-12-01T00:00:00Z",
  likes: 0,
  downloads: 0,
  size_bytes: 1,
  lfs_bytes: 0,
};

describe("RepoCard", () => {
  it("shows the title and description of the card", () => {
    const summary = { title: "Dawn chorus", description: "Field recordings" };
    render(<RepoCard repo={{ ...repo, summary }} />);
    const link = screen.getByRole("link", { name: "datasets/birdsong/dawn" });
    expect(link).toHaveTextContent(/^birdsong\/dawn$/);
    expect(screen.getByText("Dawn chorus")).toBeInTheDocument();
    expect(screen.getByText("Field recordings")).toBeInTheDocument();
  });

  it("prefers the description in the settings", () => {
    const summary = { description: "From the card" };
    render(<RepoCard repo={{ ...repo, description: "From the settings", summary }} />);
    expect(screen.getByText("From the settings")).toBeInTheDocument();
    expect(screen.queryByText("From the card")).not.toBeInTheDocument();
  });
});
