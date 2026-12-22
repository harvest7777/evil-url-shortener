import http from "k6/http";
import { check } from "k6";

const baseURL = __ENV.BASE_URL;
if (!baseURL) {
  throw new Error("BASE_URL is not set");
}

export const options = {
  stages: [
    { duration: "10s", target: 10 },
    { duration: "50s", target: 500 },
  ],
  summaryTrendStats: ["med", "p(95)", "p(99)", "max"],
};

const body = JSON.stringify({ url: "https://example.com" });

export default function () {
  const response = http.post(`${baseURL}/shorten`, body);
  check(response, { "is a 201": (r) => r.status === 201 });
}
