# Employee service

The employee service connects to auth-service over gRPC mutual TLS to create employee or tenant user accounts.

From this directory, run `go run ./cmd/devcert` to create the employee server certificate and auth client certificate under `certs/`. It signs them with the local CA from `../auth-service/certs/`. The auth client certificate and private key stay in employee-service. `EMPLOYEE_AUTH_CA_FILE` defaults to `../auth-service/certs/ca.crt`; `EMPLOYEE_AUTH_MTLS_CERT_FILE` and `EMPLOYEE_AUTH_MTLS_KEY_FILE` default to `certs/employee-auth-client.crt` and `certs/employee-auth-client.key`.

Set `AUTH_GRPC_TARGET` (defaults to `localhost:8081`) and `AUTH_GRPC_SERVER_NAME` (defaults to `localhost`) as needed.

Add `employee-service.rentix.internal` to auth-service's `AUTH_ALLOWED_CLIENTS`. With the local development certificates, `authclient.NewFromEnv()` creates the client and `EmpService.CreateMember(ctx, email, role)` invokes the RPC. The accepted roles are `employee` and `tenant`.
