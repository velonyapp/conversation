CREATE TABLE conversations (
    id          CHAR(36) PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT NOT NULL,
    create_time TIMESTAMP(6) NOT NULL,
    update_time TIMESTAMP(6) NOT NULL,
    version     INT NOT NULL
) ENGINE = InnoDB;

CREATE TABLE users (
    id CHAR(36) PRIMARY KEY
) ENGINE = InnoDB;

CREATE TABLE agents (
    id CHAR(36) PRIMARY KEY
) ENGINE = InnoDB;

CREATE TABLE conversation_users (
    id              CHAR(36) PRIMARY KEY,
    conversation_id CHAR(36) NOT NULL,
    user_id         CHAR(36) NOT NULL,
    role            TINYINT UNSIGNED NOT NULL,
    create_time     TIMESTAMP(6) NOT NULL,
    update_time     TIMESTAMP(6) NOT NULL,
    version         INT NOT NULL,

    INDEX idx_conversation_users_conversation_id_role_update_time (conversation_id, role, update_time),

    UNIQUE KEY uq_conversation_users_user_id_conversation_id (user_id, conversation_id),

    CONSTRAINT fk_conversation_users_conversation_id
        FOREIGN KEY (conversation_id)
        REFERENCES conversations (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_conversation_users_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE conversation_agents (
    id              CHAR(36) PRIMARY KEY,
    conversation_id CHAR(36) NOT NULL,
    agent_id        CHAR(36) NOT NULL,
    create_time     TIMESTAMP(6) NOT NULL,

    INDEX idx_conversation_agents_conversation_id_create_time (conversation_id, create_time),

    UNIQUE KEY uq_conversation_agents_agent_id_conversation_id (agent_id, conversation_id),

    CONSTRAINT fk_conversation_agents_conversation_id
        FOREIGN KEY (conversation_id)
        REFERENCES conversations (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_conversation_agents_agent_id
        FOREIGN KEY (agent_id)
        REFERENCES agents (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE conversation_invites (
    id              CHAR(36) PRIMARY KEY,
    conversation_id CHAR(36) NOT NULL,
    user_id         CHAR(36),
    code            CHAR(16) COLLATE utf8mb4_bin NOT NULL,
    use_count       INT NOT NULL DEFAULT 0,
    max_use_count   INT,
    expire_time     TIMESTAMP(6) NULL,
    create_time     TIMESTAMP(6) NOT NULL,
    update_time     TIMESTAMP(6) NOT NULL,
    version         INT NOT NULL,

    UNIQUE KEY uq_conversation_invites_conversation_id_code (conversation_id, code),
    INDEX idx_conversation_invites_conversation_id_create_time (conversation_id, create_time),
    INDEX idx_conversation_invites_expire_time (expire_time),

    CONSTRAINT fk_conversation_invites_conversation_id
        FOREIGN KEY (conversation_id)
        REFERENCES conversations (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_conversation_invites_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE SET NULL
) ENGINE = InnoDB;

CREATE TABLE messages (
    id              CHAR(36) PRIMARY KEY,
    conversation_id CHAR(36) NOT NULL,
    author_type     TINYINT UNSIGNED NOT NULL,
    user_id         CHAR(36),
    agent_id        CHAR(36),
    content         MEDIUMTEXT NOT NULL,
    create_time     TIMESTAMP(6) NOT NULL,
    update_time     TIMESTAMP(6) NOT NULL,
    version         INT NOT NULL,

    INDEX idx_messages_conversation_id_create_time (conversation_id, create_time),

    CONSTRAINT fk_messages_conversation_id
        FOREIGN KEY (conversation_id)
        REFERENCES conversations (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_messages_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE SET NULL,
    CONSTRAINT fk_messages_agent_id
        FOREIGN KEY (agent_id)
        REFERENCES agents (id)
        ON DELETE SET NULL
) ENGINE = InnoDB;

CREATE TABLE outbox_events (
    id             CHAR(36) PRIMARY KEY,
    type           TEXT NOT NULL,
    aggregate_id   TEXT NOT NULL,
    aggregate_type TEXT NOT NULL,
    payload        JSON NOT NULL,
    occur_time     DATETIME(6) NOT NULL,

    INDEX idx_outbox_events_occur_time (occur_time)
) ENGINE = InnoDB;
