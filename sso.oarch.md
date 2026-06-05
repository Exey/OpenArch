# sso-pz

## cmd/cli

```openarch
component cmd/cli {
  owns: CommandContext
  calls: internal/config
  calls: internal/domain/entity
  calls: internal/domain/vo
  calls: internal/infrastructure/database/postgres
  tags: go
}
```

## cmd/server

```openarch
component cmd/server {
  calls: docs
  calls: internal/providers
  tags: go
}
```

## docs

```openarch
component docs {
  tags: go
}
```

## internal/app/cqrs/command

```openarch
component internal/app/cqrs/command {
  owns: CreateGroupCommand, CreateGroupCommandHandler, DeleteGroupCommand, DeleteGroupCommandHandler, GroupRepository, LoginCommand, LoginCommandHandler, LoginCommandUserRepository, OAuthLoginCallbackCommand, OAuthLoginCallbackCommandHandler, OAuthLoginCallbackRoleRepository, OAuthLoginCallbackUserRepository, RefreshTokenCommand, RefreshTokenCommandHandler, RefreshTokenCommandUserRepository, UpdateGptModel, UpdateGptModelRepository, UpdateGroupCommand, UpdateGroupCommandHandler, UpsertGptModelHandler
  calls: internal/app/cqrs/dto
  calls: internal/config
  calls: internal/domain/entity
  calls: internal/domain/errors
  calls: internal/domain/service
  calls: internal/domain/vo
  calls: internal/infrastructure/oauth2
  tags: go
}
```

## internal/app/cqrs/dto

```openarch
component internal/app/cqrs/dto {
  owns: GptModel, Group, LoginResponse, OAuthLoginCallbackResponse, RefreshResponse, UserResponse
  calls: internal/domain/entity
  tags: go
}
```

## internal/app/cqrs/query

```openarch
component internal/app/cqrs/query {
  owns: DetailGptModel, DetailGptModelHandler, DetailGptModelRepository, DetailGroup, DetailGroupHandler, DetailGroupRepository, GetUserByIDQuery, GetUserByIDQueryHandler, GetUserByIDUserRepository, ListGptModel, ListGptModelHandler, ListGptModelRepository, ListGroup, ListGroupHandler, ListGroupRepository, OAuthLoginURLQuery, OAuthLoginURLQueryHandler, ValidateAccessTokenQuery, ValidateAccessTokenQueryHandler, ValidateAccessTokenUserRepository
  calls: internal/app/cqrs/dto
  calls: internal/domain/entity
  calls: internal/domain/errors
  calls: internal/domain/repository
  calls: internal/domain/service
  calls: internal/domain/vo
  calls: internal/infrastructure/oauth2
  tags: go
}
```

## internal/config

```openarch
component internal/config {
  owns: AppConfig, Environment
  calls: internal/infrastructure/mail
  calls: internal/infrastructure/oauth2
  tags: go
}
```

## internal/domain/entity

```openarch
component internal/domain/entity {
  owns: BaseEntity, Department, DepartmentParams, Event, Group, GroupParams, GroupStorageParams, OAuth2Account, OauthParams, Position, PositionParams, Project, ProjectParams, Role, RoleParams, User, UserParams, UserRole, UserStorageParams
  calls: internal/domain/vo
  calls: pkg/domain
  tags: go
}
```

## internal/domain/errors

```openarch
component internal/domain/errors {
  owns: AlreadyExistsError, ForbiddenError, InternalError, NotFoundError, UnauthorizedError, ValidationError
  tags: go
}
```

## internal/domain/repository

```openarch
component internal/domain/repository {
  owns: GroupFilters, GroupFiltersOpt, ProjectFilters, ProjectRepository, RoleRepository, UserRepository
  calls: internal/domain/entity
  tags: go
}
```

## internal/domain/service

```openarch
component internal/domain/service {
  owns: TokenDomainService
  calls: internal/config
  calls: internal/domain/vo
  tags: go
}
```

## internal/domain/vo

```openarch
component internal/domain/vo {
  owns: BaseID, Email, Password, Token, TokenClaims, TokenType
  tags: go
}
```

## internal/infrastructure/database/migrations

```openarch
component internal/infrastructure/database/migrations {
  owns: Migrate, Options
  tags: go
}
```

## internal/infrastructure/database/postgres

```openarch
component internal/infrastructure/database/postgres {
  owns: DepartmentRepository, GptModelRepository, GroupRepository, PositionRepository, RoleRepository, UserRepository
  calls: internal/app/cqrs/dto
  calls: internal/app/cqrs/query
  calls: internal/domain/entity
  calls: internal/domain/errors
  calls: internal/domain/repository
  calls: internal/infrastructure/database/migrations
  tags: go
}
```

## internal/infrastructure/mail

```openarch
component internal/infrastructure/mail {
  owns: Config, EmailSender, SMTPSender
  tags: go
}
```

## internal/infrastructure/oauth2

```openarch
component internal/infrastructure/oauth2 {
  owns: ADFSAccessClaims, ADFSClientConfig, ADFSConfig, ADFSIDClaims, ADFSProvider, BaseProvider, Client, Config, OAuth2CallbackResponse, OAuth2Response, OAuthClaims, Provider, RefreshToken, StateData, StateEncryption
  tags: go
}
```

## internal/infrastructure/redis

```openarch
component internal/infrastructure/redis {
  owns: TokenClient
  calls: internal/config
  calls: internal/infrastructure/oauth2
  tags: go
}
```

## internal/interfaces/grpc

```openarch
component internal/interfaces/grpc {
  owns: AuthServer, GptModelServer, GroupServer, OAuth2Server
  calls: internal/app/cqrs/command
  calls: internal/app/cqrs/dto
  calls: internal/app/cqrs/query
  calls: internal/domain/entity
  calls: internal/domain/errors
  tags: go
}
```

## internal/interfaces/http/frontend/handler

```openarch
component internal/interfaces/http/frontend/handler {
  owns: AuthHandler, OAuth2Handler, Response
  calls: internal/app/cqrs/command
  calls: internal/app/cqrs/query
  tags: go
}
```

## internal/interfaces/http/frontend/middleware

```openarch
component internal/interfaces/http/frontend/middleware {
  owns: AuthMiddleware, TokenVerifier
  tags: go
}
```

## internal/interfaces/http/frontend/router

```openarch
component internal/interfaces/http/frontend/router {
  owns: AuthHandlerInterface, AuthMiddlewareInterface, OAuth2HandlerInterface
  tags: go
}
```

## internal/interfaces/http/private/handler

```openarch
component internal/interfaces/http/private/handler {
  owns: AuthHandler, OAuth2Handler, Response
  calls: internal/app/cqrs/command
  calls: internal/app/cqrs/query
  tags: go
}
```

## internal/interfaces/http/private/middleware

```openarch
component internal/interfaces/http/private/middleware {
  owns: AuthMiddleware, TokenVerifier
  tags: go
}
```

## internal/interfaces/http/private/router

```openarch
component internal/interfaces/http/private/router {
  owns: AuthHandlerInterface, AuthMiddlewareInterface, OAuth2HandlerInterface
  tags: go
}
```

## internal/metrics

```openarch
component internal/metrics {
  tags: go
}
```

## internal/providers

```openarch
component internal/providers {
  calls: internal/app/cqrs/command
  calls: internal/app/cqrs/query
  calls: internal/config
  calls: internal/domain/service
  calls: internal/infrastructure/database/postgres
  calls: internal/infrastructure/oauth2
  calls: internal/infrastructure/redis
  calls: internal/interfaces/grpc
  calls: internal/metrics
  tags: go
}
```

## pkg/domain

```openarch
component pkg/domain {
  owns: BaseEntity, Event
  tags: go
}
```

## pkg/telemetry

```openarch
component pkg/telemetry {
  tags: go
}
```

