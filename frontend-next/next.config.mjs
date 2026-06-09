/** @type {import('next').NextConfig} */
const goBackendPort = process.env.GO_BACKEND_PORT || "8080";

const nextConfig = {
  output: "standalone",
  experimental: {
    instrumentationHook: true,
  },
  async rewrites() {
    return [
      {
        source: "/api/health",
        destination: `http://localhost:${goBackendPort}/api/health`,
      },
      {
        source: "/api/products/:path*",
        destination: `http://localhost:${goBackendPort}/api/products/:path*`,
      },
      {
        source: "/api/orders",
        destination: `http://localhost:${goBackendPort}/api/orders`,
      },
      {
        source: "/api/events/:path*",
        destination: `http://localhost:${goBackendPort}/api/events/:path*`,
      },
    ];
  },
};

export default nextConfig;
