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

export function setup() {
  const response = http.post(`${baseURL}/shorten`, JSON.stringify({ url: "https://example.com" }));
  if (response.status !== 201) {
    throw new Error(`could not create a link: ${response.status} ${response.body}`);
  }
  return { code: response.json("code") };
}

export default function ({ code }) {
  const response = http.get(`${baseURL}/${code}`, { redirects: 0 });
  check(response, { "is a 302": (r) => r.status === 302 });
}
