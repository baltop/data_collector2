# Troubleshooting & Development Tips
> Captured from session on 2025-12-19

This document serves as a reference to avoid repeating common errors encountered during the implementation of the O-OS Data Collector.

## 1. Docker & Infrastructure

### "init.sql is a directory" Error
**Symptom**: `docker-compose up` fails for Postgres with "error mounting .../init.sql to .../init.sql: not a directory".
**Cause**: If the host file (e.g., `./backend/init.sql`) does not exist when Docker starts, Docker assumes it is a directory and creates it on the host. Mounting a directory to a file path inside the container fails.
**Fix**:
1. Remove the incorrectly created directory: `rm -rf backend/init.sql` (may require `sudo`).
2. Ensure the file exists *before* starting Docker.
3. If permissions persist, rename the file (e.g., to `init_db.sql`) and update `docker-compose.yml` to break the stale cache/state.

### Port Conflicts
**Symptom**: Next.js starts on port 3001 instead of 3000.
**Cause**: Another process (or a zombie node process) is holding port 3000.
**Impact**: CORS configurations or hardcoded fetch URLs (e.g., `fetch('http://localhost:3000/...')`) will fail.
**Tip**: Always check `lsof -i :3000` before starting dev servers, or use environment variables for API base URLs to handle dynamic ports.

## 2. Frontend Development (React/Next.js)

### Data Type Mismatches (JSON vs Go)
**Problem**: Sending a numeric input field value directly to the backend yielded `400 Bad Request`.
**Details**: 
- HTML `input type="number"` value is often retrieved as a **string** in JS.
- Go's `json.Unmarshal` is strict; it may reject string "5432" for an `int` field.
**Fix**: Explicitly cast numeric inputs before sending payload.
```javascript
port: parseInt(formData.port, 10)
```

### Event Handling in Forms
**Problem**: Clicking a "Test" button inside a `<form>` triggers the `onSubmit` event by default.
**Fix**:
- Use `type="button"` for non-submit buttons.
- Or call `e.preventDefault()` in the click handler.

## 3. Backend Development (Go)

### Hardcoded Credentials
**Problem**: Authentication failed despite correct inputs because the service (Fetcher) had a hardcoded password for testing purposes.
**Fix**: Always ensure `TODO` comments for security (like "Decrypt password") are addressed before integration testing. Use configuration or passed-in contexts for credentials.

### Database Connectivity
**Tip**: When running Go outside Docker but DB inside Docker:
- Use `localhost` and the **mapped port** (e.g., 5433).
- When running Go *inside* Docker (not current setup, but for future), use the **service name** (e.g., `postgres`) and internal port (5432).

---
*Maintained by Antigravity Agent*
