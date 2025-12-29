1. Essentially supposed to be a simple project to provide file uploading to a S3 bucket, to then be displayed in a list, to be stream or re-download.

2. This will be hosted on Kubernetes and setup using terraform.

3. This also wants to be able to simulate a high amount of requests.

4. This will also want gitlab actions. to run all of this and mock deploy it somewhere.

5. `golangci-lint run` to run linter on project.


How to Run Database

docker run --name music-server -p 5433:5434 -e POSTGRES_PASSWORD=p0w3rfuL POSTGRES_USER=test POSTGRES_DB=music rd -d postgres


Today
We essentially got everything running end-to-end, where pings to the endpoint can be sent.

Next:
[] S3 Bucket Intialised using terraform.

[] - Utilise the AWS client library, either set up an account or do one locally with localstack.

[] Need to setup the database package fully, at the moment it doesn't use any packages to send data to the database.
[] - Needs to add implementation for uploading a file, this could be something to do with streams
[] - Same vice versa with downloading

[] AWS EKS Initilaised using terraform.
[] Build into dockerfile.
[] - Setup github actions to deploy/use tags. 

[] Extended goal - Use a OAUTH oidc for some auth to use the endpoints.

[] - We need Auth0.