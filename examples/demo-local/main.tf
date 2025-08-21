# examples/demo-local/main.tf

# This resource creates a simple text file on your local machine.
# It requires no providers or credentials.
resource "local_file" "hello" {
  content  = "Hello, TerraWatch! This file is managed by Terraform."
  filename = "${path.module}/hello.txt"
}