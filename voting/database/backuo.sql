-- --------------------------------------------------------
-- Host:                         127.0.0.1
-- Server version:               12.2.2-MariaDB - MariaDB Server
-- Server OS:                    Win64
-- HeidiSQL Version:             12.15.0.7171
-- --------------------------------------------------------

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET NAMES utf8 */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;


-- Dumping database structure for botohan
CREATE DATABASE IF NOT EXISTS `botohan` /*!40100 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci */;
USE `botohan`;

-- Dumping structure for table botohan.admins
CREATE TABLE IF NOT EXISTS `admins` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `full_name` varchar(160) NOT NULL,
  `email` varchar(180) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `role` enum('super_admin','admin') NOT NULL DEFAULT 'admin',
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.admins: ~1 rows (approximately)
INSERT IGNORE INTO `admins` (`id`, `full_name`, `email`, `password_hash`, `role`, `created_at`) VALUES
	(1, 'Charles Admin', 'cj.intal0913@gmail.com', '12345678', 'admin', '2026-02-28 01:20:24');

-- Dumping structure for table botohan.audit_logs
CREATE TABLE IF NOT EXISTS `audit_logs` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `performed_by` varchar(160) NOT NULL,
  `actor_role` varchar(50) NOT NULL DEFAULT 'staff',
  `action_type` enum('create','update','delete','auth') NOT NULL,
  `description` text NOT NULL,
  `target_table` varchar(60) DEFAULT NULL,
  `target_id` int(11) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_logs_action` (`action_type`),
  KEY `idx_logs_created` (`created_at`),
  KEY `idx_logs_actor` (`performed_by`(40)),
  KEY `idx_performed_by` (`performed_by`),
  KEY `idx_actor_role` (`actor_role`),
  KEY `idx_created_at` (`created_at` DESC)
) ENGINE=InnoDB AUTO_INCREMENT=38 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.audit_logs: ~37 rows (approximately)
INSERT IGNORE INTO `audit_logs` (`id`, `performed_by`, `actor_role`, `action_type`, `description`, `target_table`, `target_id`, `created_at`) VALUES
	(1, 'System', 'admin', 'create', 'Initial admin account created for Charles Admin (cj.intal0913@gmail.com).', 'admins', 1, '2026-02-28 01:20:24'),
	(2, 'Charles Admin', 'admin', 'create', 'Started election: 123', 'elections', NULL, '2026-02-28 05:09:17'),
	(3, 'Charles Admin', 'admin', 'create', 'Started election: 123', 'elections', NULL, '2026-02-28 05:28:29'),
	(4, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:29:09'),
	(5, 'Charles Admin', 'admin', 'update', 'Ended election: 123', 'elections', NULL, '2026-02-28 05:30:54'),
	(6, 'Charles Admin', 'admin', 'create', 'Started election: test run', 'elections', NULL, '2026-02-28 05:31:18'),
	(7, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:31:27'),
	(8, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:31:27'),
	(9, 'Charles Admin', 'admin', 'delete', 'Deleted candidate: jone', 'candidates', NULL, '2026-02-28 05:31:35'),
	(10, 'Charles Admin', 'admin', 'create', 'Added candidate: james (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:31:44'),
	(11, 'Charles Admin', 'admin', 'create', 'Added candidate: jacob (Barangay Councilor)', 'candidates', NULL, '2026-02-28 05:32:11'),
	(12, 'Charles Admin', 'admin', 'update', 'Ended election: test run', 'elections', NULL, '2026-02-28 05:32:37'),
	(13, 'Charles Admin', 'admin', 'create', 'Started election: another test', 'elections', NULL, '2026-02-28 05:32:55'),
	(14, 'Charles Admin', 'admin', 'create', 'Added candidate: jone2 (SK Chairperson)', 'candidates', NULL, '2026-02-28 05:33:05'),
	(15, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:33:13'),
	(16, 'Charles Admin', 'admin', 'create', 'Added candidate: james1 (Barangay Councilor)', 'candidates', NULL, '2026-02-28 05:33:23'),
	(17, 'Charles Admin', 'admin', 'create', 'Added candidate: james2 (Barangay Captain)', 'candidates', NULL, '2026-02-28 05:33:31'),
	(18, 'Charles Admin', 'admin', 'create', 'Added candidate: james3 (Barangay Councilor)', 'candidates', NULL, '2026-02-28 05:33:42'),
	(19, 'Charles Admin', 'admin', 'create', 'Started election: test', 'elections', NULL, '2026-03-01 18:15:44'),
	(20, 'Charles Admin', 'admin', 'update', 'Ended election: test', 'elections', NULL, '2026-03-01 18:15:59'),
	(21, 'Charles Admin', 'admin', 'update', 'Ended election: test', 'elections', NULL, '2026-03-01 18:16:00'),
	(22, 'Charles Admin', 'admin', 'update', 'Ended election: test', 'elections', NULL, '2026-03-01 18:16:09'),
	(23, 'Charles Admin', 'admin', 'create', 'Added staff: sadas asdasda', 'staffs', NULL, '2026-03-01 20:28:51'),
	(24, 'Charles Admin', 'admin', 'create', 'Started election: 123', 'elections', NULL, '2026-03-01 20:29:48'),
	(25, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Barangay Captain)', 'candidates', NULL, '2026-03-01 20:29:56'),
	(26, 'Charles Admin', 'admin', 'create', 'Added staff: charles 1231231', 'staffs', NULL, '2026-03-01 21:20:20'),
	(27, 'Charles Admin', 'admin', 'create', 'Added staff: sadas john', 'staffs', NULL, '2026-03-01 22:28:41'),
	(28, 'Charles Admin', 'admin', 'create', 'Started election: 10000', 'elections', NULL, '2026-03-02 00:54:25'),
	(29, 'Charles Admin', 'admin', 'create', 'Created pending election: testing 1', 'elections', NULL, '2026-03-02 04:16:53'),
	(30, 'Charles Admin', 'admin', 'create', 'Added candidate: james (Councilor - District 3)', 'candidates', NULL, '2026-03-02 04:17:18'),
	(31, 'Charles Admin', 'admin', 'create', 'Added candidate: jacob (Vice Mayor)', 'candidates', NULL, '2026-03-02 04:17:30'),
	(32, 'Charles Admin', 'admin', 'create', 'Added candidate: jone2 (Councilor - District 1)', 'candidates', NULL, '2026-03-02 04:17:39'),
	(33, 'Charles Admin', 'admin', 'create', 'Added candidate: jone (Mayor)', 'candidates', NULL, '2026-03-02 04:17:46'),
	(34, 'Charles Admin', 'admin', 'create', 'Added candidate: james2 (Mayor)', 'candidates', NULL, '2026-03-02 04:17:56'),
	(35, 'Charles Admin', 'admin', 'create', 'Added candidate: james15 (Vice Mayor)', 'candidates', NULL, '2026-03-02 04:18:13'),
	(36, 'Charles Admin', 'admin', 'create', 'Added candidate: jacob (Councilor - District 6)', 'candidates', NULL, '2026-03-02 04:18:25'),
	(37, 'Charles Admin', 'admin', 'update', 'Launched election: testing 1', 'elections', NULL, '2026-03-02 04:18:51');

-- Dumping structure for table botohan.candidate_applications
CREATE TABLE IF NOT EXISTS `candidate_applications` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `full_name` varchar(255) NOT NULL,
  `first_name` varchar(100) NOT NULL,
  `middle_name` varchar(100) DEFAULT '',
  `last_name` varchar(100) NOT NULL,
  `email` varchar(255) NOT NULL,
  `password` varchar(255) NOT NULL DEFAULT '',
  `ballot_number` varchar(20) NOT NULL DEFAULT '',
  `is_verified` tinyint(1) NOT NULL DEFAULT 0,
  `position` varchar(50) NOT NULL,
  `district` varchar(20) DEFAULT '',
  `motto` text NOT NULL,
  `coc_file_path` varchar(500) NOT NULL,
  `ref_number` varchar(30) NOT NULL,
  `status` enum('pending','approved','rejected') NOT NULL DEFAULT 'pending',
  `reviewed_by` varchar(255) DEFAULT NULL,
  `reviewed_at` datetime DEFAULT NULL,
  `notes` text DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ref_number` (`ref_number`),
  UNIQUE KEY `uq_ballot_number` (`ballot_number`),
  KEY `idx_status` (`status`),
  KEY `idx_position` (`position`),
  KEY `idx_email` (`email`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.candidate_applications: ~1 rows (approximately)
INSERT IGNORE INTO `candidate_applications` (`id`, `full_name`, `first_name`, `middle_name`, `last_name`, `email`, `password`, `ballot_number`, `is_verified`, `position`, `district`, `motto`, `coc_file_path`, `ref_number`, `status`, `reviewed_by`, `reviewed_at`, `notes`, `created_at`, `updated_at`) VALUES
	(1, 'charles s johns', 'charles', 's', 'johns', 'dasd@gmail.com', '12345678', '307-216', 1, 'Mayor', '', 'asdasd', '1774920693018496800_coc_Screenshot1.png', 'CAND-532300', 'approved', NULL, NULL, NULL, '2026-03-31 09:31:33', '2026-03-31 09:31:48');

-- Dumping structure for table botohan.candidates
CREATE TABLE IF NOT EXISTS `candidates` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `election_id` int(11) NOT NULL,
  `full_name` varchar(160) NOT NULL,
  `platform` text DEFAULT NULL,
  `position` varchar(100) DEFAULT NULL,
  `district` varchar(100) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_candidates_election` (`election_id`),
  CONSTRAINT `fk_candidates_election` FOREIGN KEY (`election_id`) REFERENCES `elections` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=19 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.candidates: ~17 rows (approximately)
INSERT IGNORE INTO `candidates` (`id`, `election_id`, `full_name`, `platform`, `position`, `district`, `created_at`) VALUES
	(1, 2, 'jone', '', 'Barangay Captain', 'District 6', '2026-02-28 05:29:09'),
	(2, 3, 'jone', '', 'Barangay Captain', 'District 6', '2026-02-28 05:31:27'),
	(4, 3, 'james', '', 'Barangay Captain', 'District 6', '2026-02-28 05:31:44'),
	(5, 3, 'jacob', '', 'Barangay Councilor', 'District 6', '2026-02-28 05:32:11'),
	(6, 4, 'jone2', '', 'SK Chairperson', 'District 6', '2026-02-28 05:33:05'),
	(7, 4, 'jone', '', 'Barangay Captain', 'District 6', '2026-02-28 05:33:13'),
	(8, 4, 'james1', '', 'Barangay Councilor', 'District 6', '2026-02-28 05:33:23'),
	(9, 4, 'james2', '', 'Barangay Captain', 'District 6', '2026-02-28 05:33:31'),
	(10, 4, 'james3', '', 'Barangay Councilor', 'District 6', '2026-02-28 05:33:42'),
	(11, 6, 'jone', '', 'Barangay Captain', 'District 6', '2026-03-01 20:29:56'),
	(12, 8, 'james', '', 'Councilor', '3', '2026-03-02 04:17:18'),
	(13, 8, 'jacob', '', 'Vice Mayor', '', '2026-03-02 04:17:30'),
	(14, 8, 'jone2', '', 'Councilor', '1', '2026-03-02 04:17:39'),
	(15, 8, 'jone', '', 'Mayor', '', '2026-03-02 04:17:46'),
	(16, 8, 'james2', '', 'Mayor', '', '2026-03-02 04:17:56'),
	(17, 8, 'james15', '', 'Vice Mayor', '', '2026-03-02 04:18:13'),
	(18, 8, 'jacob', '', 'Councilor', 'District 6', '2026-03-02 04:18:25');

-- Dumping structure for table botohan.elections
CREATE TABLE IF NOT EXISTS `elections` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) NOT NULL,
  `description` text DEFAULT NULL,
  `start_at` datetime NOT NULL,
  `end_at` datetime NOT NULL,
  `is_active` tinyint(1) NOT NULL DEFAULT 0,
  `total_votes` int(11) NOT NULL DEFAULT 0,
  `created_by` int(11) NOT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_elections_active` (`is_active`),
  KEY `fk_elections_admin` (`created_by`),
  CONSTRAINT `fk_elections_admin` FOREIGN KEY (`created_by`) REFERENCES `admins` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.elections: ~8 rows (approximately)
INSERT IGNORE INTO `elections` (`id`, `title`, `description`, `start_at`, `end_at`, `is_active`, `total_votes`, `created_by`, `created_at`) VALUES
	(1, '123', '', '2026-02-28 05:10:00', '2026-02-28 05:12:00', 0, 0, 1, '2026-02-28 05:09:17'),
	(2, '123', '', '2026-02-28 05:29:00', '2026-02-28 05:30:54', 0, 0, 1, '2026-02-28 05:28:29'),
	(3, 'test run', '', '2026-02-28 05:31:00', '2026-02-28 05:32:37', 0, 0, 1, '2026-02-28 05:31:18'),
	(4, 'another test', '', '2026-02-28 05:32:00', '2026-02-28 06:32:00', 0, 0, 1, '2026-02-28 05:32:55'),
	(5, 'test', 'asdad', '2026-03-01 18:16:00', '2026-03-01 18:16:09', 0, 0, 1, '2026-03-01 18:15:43'),
	(6, '123', '', '2026-03-01 20:30:00', '2026-03-01 20:35:00', 0, 0, 1, '2026-03-01 20:29:48'),
	(7, '10000', '', '2026-03-02 00:55:00', '2026-03-02 01:00:00', 0, 0, 1, '2026-03-02 00:54:25'),
	(8, 'testing 1', '', '2026-03-02 04:50:00', '2026-03-02 05:16:00', 1, 0, 1, '2026-03-02 04:16:53');

-- Dumping structure for table botohan.residents
CREATE TABLE IF NOT EXISTS `residents` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `first_name` varchar(80) NOT NULL,
  `middle_name` varchar(80) DEFAULT NULL,
  `last_name` varchar(80) NOT NULL,
  `dob` date NOT NULL,
  `gender` enum('male','female','prefer_not') NOT NULL,
  `address` varchar(255) NOT NULL,
  `district` varchar(100) DEFAULT NULL,
  `email` varchar(180) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `id_photo_path` varchar(255) NOT NULL,
  `id_photo_back_path` varchar(255) DEFAULT NULL,
  `id_photo_selfie_path` varchar(255) DEFAULT NULL,
  `is_verified` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`),
  KEY `idx_residents_email` (`email`),
  KEY `idx_residents_verified` (`is_verified`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.residents: ~6 rows (approximately)
INSERT IGNORE INTO `residents` (`id`, `first_name`, `middle_name`, `last_name`, `dob`, `gender`, `address`, `district`, `email`, `password_hash`, `id_photo_path`, `id_photo_back_path`, `id_photo_selfie_path`, `is_verified`, `created_at`, `updated_at`) VALUES
	(3, 'charles', 's', 'john', '2004-09-13', 'male', '1245 sisa st. sampaloc manila', 'District 6', 'charlesintal09@gmail.com', '123456789', '1772189264407465000_Screenshot3.png', NULL, NULL, 1, '2026-02-27 18:47:44', '2026-03-02 03:33:24'),
	(4, 'sadas', 'asdads', 'asdads', '2026-02-04', 'male', 'asdasdadsa', 'District 6', 'asd@gmail.com', '12345678', '1772189959581552200_Screenshot3.png', NULL, NULL, 1, '2026-02-27 18:59:19', '2026-03-02 03:33:25'),
	(5, 'charles', 'aada', 'john', '2026-03-05', 'male', '1245 sisa st. sampaloc manila', 'District 6', 'A@GMAIL.COM', '12345678', '1772363023693830100_Screenshot3.png', NULL, NULL, 1, '2026-03-01 19:03:43', '2026-03-02 03:33:23'),
	(6, 'sadas', 's', 'qwe13sdads', '2026-03-06', 'male', '1245 sisa st. sampaloc manila', 'District 6', '1@gmail.com', '12345678', '1772371301694528700_id_photo_Screenshot2.png', '1772371301701178200_id_photo_back_Screenshot1.png', '1772371301713100600_id_photo_selfie_Screenshot3.png', 0, '2026-03-01 21:21:41', '2026-03-02 03:00:02'),
	(7, 'dasdasda', 'asdad', 'asdasdasd', '2026-03-02', 'male', '1245 sisa st. sampaloc manila', 'District 6', 'cccc@gmail.com', '12345678', '1772382645178882200_id_photo_Screenshot3.png', '1772382645195263900_id_photo_back_Screenshot2.png', '1772382645212343100_id_photo_selfie_Screenshot1.png', 0, '2026-03-02 00:30:45', '2026-03-02 00:30:45'),
	(8, 'dasdasdac', 'asdadc', 'asdasdasdc', '2026-03-02', 'male', '1245 sisa st. sampaloc manila', 'District 6', 'ccccc@gmail.com', '12345678', '1772382896367358500_id_photo_Screenshot1.png', '1772382896372398700_id_photo_back_Screenshot1.png', '1772382896386097000_id_photo_selfie_Screenshot3.png', 0, '2026-03-02 00:34:56', '2026-03-02 00:34:56');

-- Dumping structure for table botohan.staffs
CREATE TABLE IF NOT EXISTS `staffs` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `first_name` varchar(80) NOT NULL,
  `last_name` varchar(80) NOT NULL,
  `role` enum('staff','moderator') NOT NULL,
  `email` varchar(180) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `created_by` int(11) DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT current_timestamp(),
  `updated_at` datetime NOT NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`),
  KEY `idx_staffs_email` (`email`),
  KEY `idx_staffs_active` (`is_active`),
  KEY `fk_staffs_admin` (`created_by`),
  CONSTRAINT `fk_staffs_admin` FOREIGN KEY (`created_by`) REFERENCES `admins` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.staffs: ~3 rows (approximately)
INSERT IGNORE INTO `staffs` (`id`, `first_name`, `last_name`, `role`, `email`, `password_hash`, `is_active`, `created_by`, `created_at`, `updated_at`) VALUES
	(1, 'sadas', 'asdasda', 'staff', '12@gmail.com', '12345678', 1, NULL, '2026-03-01 20:28:51', '2026-03-01 20:28:51'),
	(2, 'charles', '1231231', 'staff', '123@gmail.com', '12345678', 1, 1, '2026-03-01 21:20:20', '2026-03-01 21:20:20'),
	(3, 'sadas', 'john', 'moderator', 'ab@gmail.com', '12345678', 1, 1, '2026-03-01 22:28:41', '2026-03-01 22:28:41');

-- Dumping structure for table botohan.votes
CREATE TABLE IF NOT EXISTS `votes` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `election_id` int(11) NOT NULL,
  `resident_id` int(11) NOT NULL,
  `candidate_id` int(11) NOT NULL,
  `cast_at` datetime NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_vote_per_election` (`election_id`,`resident_id`),
  KEY `idx_votes_election` (`election_id`),
  KEY `idx_votes_candidate` (`candidate_id`),
  KEY `fk_votes_resident` (`resident_id`),
  CONSTRAINT `fk_votes_candidate` FOREIGN KEY (`candidate_id`) REFERENCES `candidates` (`id`),
  CONSTRAINT `fk_votes_election` FOREIGN KEY (`election_id`) REFERENCES `elections` (`id`),
  CONSTRAINT `fk_votes_resident` FOREIGN KEY (`resident_id`) REFERENCES `residents` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Dumping data for table botohan.votes: ~3 rows (approximately)
INSERT IGNORE INTO `votes` (`id`, `election_id`, `resident_id`, `candidate_id`, `cast_at`) VALUES
	(1, 2, 3, 1, '2026-02-28 05:29:22'),
	(2, 3, 3, 4, '2026-02-28 05:31:52'),
	(3, 4, 3, 9, '2026-02-28 05:33:49');

/*!40103 SET TIME_ZONE=IFNULL(@OLD_TIME_ZONE, 'system') */;
/*!40101 SET SQL_MODE=IFNULL(@OLD_SQL_MODE, '') */;
/*!40014 SET FOREIGN_KEY_CHECKS=IFNULL(@OLD_FOREIGN_KEY_CHECKS, 1) */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40111 SET SQL_NOTES=IFNULL(@OLD_SQL_NOTES, 1) */;
