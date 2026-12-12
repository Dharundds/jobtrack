package demo

// All companies, people and addresses are fictional (example.com / .example).
var fixtures = []app{
	{"Acme Robotics", "Backend Engineer", []step{
		{21, "applied", true, "careers@acme-robotics.example", "Application: Backend Engineer", "Applied via the careers page.", 0},
		{20, "applied", false, "no-reply@acme-robotics.example", "Thank you for applying to Acme Robotics", "We have received your application for Backend Engineer.", 0},
		{12, "interview_invite", false, "priya.nair@acme-robotics.example", "Interview invitation: Backend Engineer", "Hi, we'd love to chat. Are you free for a 45 minute video call? Pick a slot that works for you.", 0},
		{11, "interview_invite", true, "priya.nair@acme-robotics.example", "Re: Interview invitation: Backend Engineer", "Thursday afternoon works well for me.", 0},
		{3, "interview_invite", false, "priya.nair@acme-robotics.example", "Confirmed: technical round with Acme Robotics", "Your technical round is confirmed. Meeting link: https://meet.example.com/acme-tech", 2},
	}},
	{"Globex Cloud", "Platform Engineer", []step{
		{18, "applied", false, "no-reply@jobs.globex.example", "Application received - Platform Engineer", "Thanks for applying to Globex Cloud. We will review your application.", 0},
		{9, "assessment", false, "assessments@globex.example", "Your coding assessment for Platform Engineer", "Please complete the online assessment within 5 days.", 0},
		{7, "assessment", true, "assessments@globex.example", "Re: Your coding assessment", "Submitted. Thank you!", 0},
		{1.5, "interview_invite", false, "dan.okafor@globex.example", "Next steps with Globex Cloud", "Great work on the assessment. Can we set up a call to talk through the role?", 0},
	}},
	{"Initech", "Senior Software Engineer", []step{
		{34, "applied", false, "no-reply@initech.example", "We received your application", "Thank you for applying to Initech.", 0},
		{26, "interview_invite", false, "m.silva@initech.example", "Schedule a call with Initech", "Hi, I'm a recruiter at Initech and would like to schedule a short call.", 0},
		{20, "interview_invite", false, "m.silva@initech.example", "Interview panel - Senior Software Engineer", "Final round panel interview scheduled.", 0},
		{6, "offer", false, "hr@initech.example", "Offer letter - Senior Software Engineer", "We are pleased to offer you the Senior Software Engineer position. Details attached.", 0},
	}},
	{"Example Labs", "Full Stack Developer", []step{
		{40, "applied", false, "no-reply@examplelabs.example", "Application received", "We have received your application for Full Stack Developer.", 0},
		{29, "rejected", false, "talent@examplelabs.example", "Update on your application", "Unfortunately we have decided to pursue other candidates at this time.", 0},
	}},
	{"Northwind Systems", "Go Developer", []step{
		{14, "applied", false, "no-reply@northwind.example", "Thank you for applying to Northwind Systems", "Your application for Go Developer has been received.", 0},
		{4, "interview_invite", false, "hiring@northwind.example", "Phone screen - Go Developer", "We'd like to invite you to a phone screen. When are you available this week?", 0},
	}},
	{"Contoso Pay", "Backend Engineer, Payments", []step{
		{25, "applied", false, "no-reply@contosopay.example", "Application received - Backend Engineer, Payments", "Thanks for your interest in Contoso Pay.", 0},
		{19, "rejected", false, "no-reply@contosopay.example", "Your application to Contoso Pay", "Regret to inform you that we are not moving forward with your application.", 0},
	}},
	{"Fabrikam Data", "Data Platform Engineer", []step{
		{24, "applied", false, "no-reply@fabrikam.example", "We got your application!", "Thank you for applying to Fabrikam Data.", 0},
	}},
	{"Tailspin Apps", "Software Engineer II", []step{
		{19, "applied", true, "jobs@tailspin.example", "Application: Software Engineer II", "Sending my application for the Software Engineer II role.", 0},
		{18.5, "applied", false, "no-reply@tailspin.example", "Application received", "We received your application and will be in touch.", 0},
	}},
	{"Wingtip Health", "Backend Developer", []step{
		{16, "applied", false, "no-reply@wingtip.example", "Thanks for applying to Wingtip Health", "Your application has been received.", 0},
		{10, "recruiter_outreach", false, "sam.reed@wingtip.example", "Exciting opportunity at Wingtip Health", "I came across your profile and wanted to reach out about a Backend Developer opening.", 0},
		{2, "interview_invite", false, "sam.reed@wingtip.example", "Interview with the engineering team", "Would you be available for an interview next week?", 0},
	}},
	{"Litware Security", "Site Reliability Engineer", []step{
		{30, "applied", false, "no-reply@litware.example", "Application received", "Thank you for applying to Litware Security.", 0},
		{22, "rejected", false, "careers@litware.example", "Your application", "Unfortunately we will not be proceeding with your application.", 0},
	}},
	{"Lumen Freight", "Software Engineer, Logistics", []step{
		{11, "applied", false, "no-reply@lumenfreight.example", "Application received", "Thanks for applying to Lumen Freight.", 0},
		{5, "assessment", false, "hiring@lumenfreight.example", "Take-home assignment", "Please complete the take-home assignment and reply with your solution.", 0},
	}},
	{"Orbit Analytics", "Backend Engineer", []step{
		{45, "applied", false, "no-reply@orbit.example", "Thank you for applying", "We have received your application.", 0},
		{38, "rejected", false, "no-reply@orbit.example", "Application update", "We have decided to pursue other candidates.", 0},
	}},
	{"Blue Yonder Games", "Gameplay Engineer", []step{
		{3, "applied", false, "no-reply@blueyonder.example", "Application received - Gameplay Engineer", "Thanks for applying!", 0},
	}},
}
