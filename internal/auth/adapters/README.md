# Adapters for Authentication Module

This directory contains concrete implementations of repository adapters that interface with the database (e.g., Postgres) to persist and retrieve property and owner data.

## Overview
- **User Repository:**  
  Implements the user.Repository interface using Postgres.  
- Additional query helper functions are provided to support complex database operations.

## Directory Structure

```
internal/properties/adapters
├── user_repository_mongo_impl.go  // Postgres implementation for user repository
```

## Customization
- Modify repository implementations as business requirements change.
- Update query helpers as needed while ensuring adherence to domain-driven interfaces.

## Contributing
- Ensure that changes align with the interfaces defined in the ports package.
- Update tests accordingly.