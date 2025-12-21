import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: 'standalone',
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'http://localhost:8000/api/:path*',
      },
    ];
  },
  // @ts-ignore
  allowedDevOrigins: ['802afc405aa0b1d3-223-204-64-91.serveousercontent.com'],
};

export default nextConfig;
