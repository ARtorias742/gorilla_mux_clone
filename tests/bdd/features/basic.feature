Feature: gorilla_mux_clone
  Scenario: Basic smoke path
    Given the application is configured
    When the main user path is exercised
    Then the application responds successfully
