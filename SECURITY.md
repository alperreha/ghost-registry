# Security

Only use a relay that you trust with the images you share. TLS terminates at the relay. Credentials expire, but a recipient can keep any data they download.

Keep service account JSON, GitHub OAuth secrets, API tokens and Docker passwords outside the repository. Set deployment secrets through the [Fly setup guide](FIREBASE.md). The web app receives public Firebase SDK settings. Restrict sign-in domains, keep [Firestore client access closed](firestore.rules) and use a separate service account per environment.

If a connection credential leaks, select **Revoke** and create a new connection. If a deployment credential leaks, rotate it at the provider and replace the deployment secret.

## Reporting

Use the repository’s **Security → Report a vulnerability** option if enabled. Otherwise contact the maintainer privately through their [GitHub profile](https://github.com/alperreha). Do not post keys, image contents, personal data or exploit details in public issues. Include the affected version, impact and a minimal reproduction with test data.
