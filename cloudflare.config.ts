import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "vpn233",
    compatibilityDate: "2026-12-06",
    assets: {
      basePath: "/",
    },
    domains: ["vpn.neko233.com"],
  },
});
