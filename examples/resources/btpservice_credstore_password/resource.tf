resource "btpservice_credstore_password" "example" {
  name     = "my-db-password"
  username = "dbadmin"
  value    = "S3cr3tP@ssw0rd!"
}
