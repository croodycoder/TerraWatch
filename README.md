# 🔭 TerraWatch

[![CI Status](https://github.com/croodycoder/TerraWatch/actions/workflows/test.yml/badge.svg)](https://github.com/croodycoder/TerraWatch/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A simple, focused GitHub Action to detect Terraform infrastructure drift and notify you before it becomes a problem.

---

## 🚨 The Problem: Silent Infrastructure Drift

You use Terraform as your single source of truth for infrastructure. But then...

- A critical incident happens at 3 AM, and someone makes a **manual change** in the AWS/Azure/GCP console to fix it.
- A developer with console access "quickly" modifies a security group to test something.
- An automated process outside of Terraform changes a resource tag.

The change is never back-ported to the Terraform code. Now, your live infrastructure **no longer matches your configuration**. This is a ticking time bomb. The next `terraform apply` could unexpectedly revert a critical fix or destroy a resource you didn't know had changed.

## ✅ The Solution: TerraWatch

TerraWatch automates the detection of this drift. It's a simple GitHub Action that you can add to your repository on a schedule.

It runs `terraform plan` and checks the exit code. If there are any differences between your code and the real-world infrastructure, the action **fails the workflow**, immediately notifying you via GitHub's built-in alerting.

### 🌟 Features

- **Lightweight & Focused:** Does one thing perfectly: detects drift.
- **Easy Integration:** Drop it into any repository with a simple workflow file.
- **Secure:** Uses the official HashiCorp Terraform image and expects cloud credentials to be passed via GitHub Secrets.
- **Immediate Visibility:** Fails your workflow on drift detection, making the problem visible to the whole team.

## 🚀 Getting Started

In your repository containing Terraform code, create a new workflow file at `.github/workflows/drift-check.yml`.

```yaml
# .github/workflows/drift-check.yml

name: Daily Terraform Drift Check

on:
  # Run on a schedule (e.g., every day at 8 AM UTC)
  schedule:
    - cron: '0 8 * * *'
  # Allow manual triggering from the GitHub Actions UI
  workflow_dispatch:

jobs:
  terrawatch:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v3

      - name: Check for Production Drift
        # Use the TerraWatch action from your repository!
        uses: croodycoder/TerraWatch@v1.0.0
        with:
          # The path to the directory containing your Terraform root module
          path: ./infra/production
        env:
          # Pass cloud credentials securely using GitHub Secrets
          # Example for AWS:
          AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID }}
          AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
          # Example for GCP:
          # GOOGLE_CREDENTIALS: ${{ secrets.GCP_CREDENTIALS }}
          # Example for Azure:
          # ARM_CLIENT_ID: ${{ secrets.AZURE_CLIENT_ID }}
          # ARM_CLIENT_SECRET: ${{ secrets.AZURE_CLIENT_SECRET }}
          # ARM_SUBSCRIPTION_ID: ${{ secrets.AZURE_SUBSCRIPTION_ID }}
          # ARM_TENANT_ID: ${{ secrets.AZURE_TENANT_ID }}
```

## ⚙️ Configuration

### Inputs

| Input | Description | Required | Default |
|-------|-------------|----------|---------|
| `path` | The directory of the Terraform root module you want to check. | true | `.` |

## 🗺️ Roadmap & Contributing

TerraWatch is built to be simple, but there's always room for improvement! Contributions are welcome and encouraged. Feel free to open an issue or submit a pull request.

Here are some ideas for future features:

- **Enhanced Notifications:** Add support for posting drift reports to Slack, Discord, or Microsoft Teams.
- **JSON Output:** Add a flag to output a machine-readable JSON report of the drift.
- **Resource Ignoring:** Add support for a `.terrawatch-ignore` file to specify resources that should be ignored during drift detection.
- **Support for Other Tools:** Add modes to check for drift with OpenTofu (`--tf-bin tofu`) or even Pulumi.
- **Automatic Issue Creation:** Add an option to automatically create a GitHub Issue with the plan output when drift is detected.

## 📄 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

---

> **Note:** The CI status badge at the top of this file is configured to look for a workflow file named `test.yml`. To make it work, you can create a simple workflow in your repository at `.github/workflows/test.yml` that runs on every push and uses your action against the `examples/demo-local` directory.
