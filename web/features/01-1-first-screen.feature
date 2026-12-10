Feature: Subscribe to a feed

  Scenario: 01-1
    Given you have no feeds yet
    When you open Feedling
    Then the first screen says "Welcome to Feedling" and "Pick a few feeds to start reading." with one Browse feeds button.
