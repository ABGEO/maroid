# The policy of the AppRole that the hub logs in with. It reaches the transit keys
# of a user and of a workspace, and nothing else.
path "transit/encrypt/maroid-user-*" { capabilities = ["update"] }
path "transit/decrypt/maroid-user-*" { capabilities = ["update"] }
path "transit/encrypt/maroid-workspace-*" { capabilities = ["update"] }
path "transit/decrypt/maroid-workspace-*" { capabilities = ["update"] }
path "transit/keys/maroid-user-*" {
  capabilities = ["update"]
  allowed_parameters = { "deletion_allowed" = [true] }
}
path "transit/keys/maroid-workspace-*" {
  capabilities = ["read", "update", "delete"]
  allowed_parameters = { "deletion_allowed" = [true] }
}
