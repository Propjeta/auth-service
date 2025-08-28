# Domain Models

This directory contains the core domain models and business rules for managing users. The domain layer encapsulates the entities, their validation rules, and factory methods to create or map between domain models and persistence models.

## Directory Structure

```
internal/properties/domain
└── user
    ├── factory.go          // Factory interface and configuration for owners
    ├── factory_impl.go     // Concrete factory implementation for owners
    ├── model.go            // Domain model for an owner, with accessor methods
    ├── jwt.go              // Domain logic for JWT token creation and login eligibility
    ├── password.go         // Domain logic for password hashing and verification
    └── repository.go       // Repository interface for owners
```

## Overview

- **Domain Models:**  
  Entities such as Property and Owner, including their business attributes and validation rules.

- **JWT Logic (`jwt.go`):**  
  - `CreateVerifyEmail(j jwt.Manager) (string, error)`  
    Issue a “verify-email” token; errors if the user is already verified.  
  - `CreateResetPassword(j jwt.Manager) (string, error)`  
    Issue a “reset-password” token.  
  - `CreateRefresh(j jwt.Manager) (string, error)`  
    Issue a “refresh” token.  
  - `CreateSession(j jwt.Manager) (string, error)`  
    Issue a “session” (access) token.  
  - `CreateLogin(j jwt.Manager) (sessionToken, refreshToken string, err error)`  
    Issue both session and refresh tokens together.  
  - `CanLogin() bool`  
    Returns `true` if the user is active **and** verified.

- **Password Logic (`password.go`):**  
  - `ChangePassword(password string) error`  
    Generate a new salted hash for the provided password and store it.  
  - `IsPasswordCorrect(password string) (bool, error)`  
    Verify a raw password against the stored hash.

- **Factories:**  
  Each domain entity has an associated factory (and implementation) that is responsible for creating new instances and mapping between persistence and domain representations.

- **Repositories:**  
  The domain layer defines repository interfaces to abstract data persistence. Implementations for these interfaces are provided in the adapters layer.

## Customization

- Update the factory configurations in `factory.go` or `factory_impl.go` to adjust how entities are instantiated.
- Enhance business rules by modifying the models or adding new domain behavior.
- Ensure consistency between domain validations and external requirements.

## Contributing

When modifying this folder:
- Follow Domain-Driven Design guidelines.
- Update tests in the application layer if domain behavior changes.
- Use meaningful error messages and validate configuration in factories.