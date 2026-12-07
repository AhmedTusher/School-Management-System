// Opening this page from a file (not through the Go server) points to the
// default local server; otherwise stay on the same server that served the page.
const portalAddress = location.protocol === "file:" ? "http://localhost:8080/login" : "/login";
document.getElementById("portalLink").href = portalAddress;
location.replace(portalAddress);
