// Generated shared error types by IlmarAI
#![allow(dead_code, unused_imports)]

use thiserror::Error;

#[derive(Debug, Error)]
pub enum CalculationError {
    #[error("Internal error: {0}")]
    Internal(String),
    #[error("Database error: {0}")]
    Database(String),
    #[error("Not found: {0}")]
    NotFound(String),
}
