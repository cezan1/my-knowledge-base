---
name: "knowledge-base-manager"
description: "Manages Knowledge Base application development. Invoke when fixing bugs, adding features, or making changes that require container rebuild/restart."
---

# Knowledge Base Manager

This skill manages the Knowledge Base application development workflow with the following rules:

## Core Principles

### 1. Data Protection
- **ALLOWED**: Adding new test data, creating new conversations/documents
- **PROHIBITED**: Deleting or modifying existing user data in the database
- **PROHIBITED**: Running scripts that clear existing data (e.g., mock_data.sql that deletes tables)

### 2. Container Management
After making code changes:
- **Frontend changes**: Rebuild and restart frontend container
- **Backend changes**: Rebuild and restart backend container  
- **Both changed**: Rebuild and restart both containers
- **Database schema changes**: Recreate database volume and restart all containers

### 3. Hardcoding Awareness
- **CRITICAL**: Before implementing any feature, search for existing hardcoded values
- **MANDATORY**: Remove any hardcoded default values (e.g., model names, URLs, credentials)
- **REQUIRED**: Use configuration tables or environment variables instead
- **NOTIFICATION**: Inform user when hardcoded values are found and removed

## Usage Workflow

1. **Analyze Request**: Understand what needs to be changed
2. **Search for Hardcode**: Check for any hardcoded values related to the change
3. **Implement Fix**: Make changes carefully, preserving existing data
4. **Build & Restart**: Rebuild and restart appropriate containers
5. **Verify**: Confirm the fix works without data loss

## Example Commands

```bash
# Rebuild frontend only
docker-compose up -d --build frontend

# Rebuild backend only
docker-compose up -d --build api

# Rebuild both
docker-compose up -d --build

# Database schema change (CAUTION: clears data!)
docker-compose down -v
docker-compose up -d
```

## Important Notes

- Always verify data integrity before and after changes
- Never run destructive database scripts on production data
- Document all changes made for transparency
- Test thoroughly after container restart

## Frontend Port Configuration

- **Preferred Port**: `http://localhost:5173`
- **Config File**: `vite.config.ts`
- **Current Status**: Port 5173 is occupied by Docker service (PID 11288). If port 5173 is needed, stop Docker service first or change the port in `vite.config.ts`.