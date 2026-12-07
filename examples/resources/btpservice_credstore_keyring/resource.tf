resource "btpservice_credstore_keyring" "example" {
  name            = "my-data-encryption-key"
  length          = 32
  exportable      = false
  rotation_period = 90
}
